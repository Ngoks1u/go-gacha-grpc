package service

import (
	"context"
	"fmt"
	"go-gacha-service/global"
	"go-gacha-service/internal/model"
	"go-gacha-service/pb"
	"go-gacha-service/utils"
	"math/rand"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PlayerService struct {
	pb.UnimplementedPlayerServiceServer
	MongoClient *mongo.Client
	RedisClient *redis.Client
}

func NewPlayerService(m *mongo.Client, r *redis.Client) *PlayerService {
	return &PlayerService{
		MongoClient: m,
		RedisClient: r,
	}
}

func (s *PlayerService) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {

	// 检查参数
	if req.UserName == "" || req.Password == "" {
		return &pb.RegisterResponse{Code: 400, Msg: "参数不能为空"}, nil
	}

	encryptedPwd, err := utils.EncryptPassword(req.Password)
	if err != nil {
		return &pb.RegisterResponse{Code: 400, Msg: "密码有问题"}, nil
	}

	newPlayer := &model.Player{
		UserName:  req.UserName,
		Password:  encryptedPwd,
		Diamonds:  int64(global.ServerConfigObj.Game.InitialDiamonds),
		Gold:      10000,
		Inventory: []model.Card{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result, err := global.MongoDb.Collection("players").InsertOne(ctx, newPlayer)
	if err != nil {
		global.Log.Error("create player failed:" + err.Error())
		return &pb.RegisterResponse{Code: 500, Msg: "创建失败"}, err
	}

	newPlayer.ID = result.InsertedID.(primitive.ObjectID)

	return &pb.RegisterResponse{
		Code:   200,
		UserId: newPlayer.ID.Hex(),
		Msg:    "创建成功",
	}, nil
}

type GachaRule struct {
	Threshold int        // 阈值 (小于这个值就中奖)
	BaseCard  model.Card // 对应的卡牌模板
}

var gachaPool = []GachaRule{
	{100, model.Card{Name: "阿尔托莉雅(SSR)", Star: 5}}, // 0-99 (1%)
	{1000, model.Card{Name: "卫宫士郎(SR)", Star: 4}},   // 100-999 (9%)
	{10000, model.Card{Name: "普通的卫兵(R)", Star: 3}}, // 1000-9999 (90%)
}

func (s *PlayerService) Gacha(ctx context.Context, req *pb.GachaRequest) (*pb.GachaResponse, error) {
	oid, err := primitive.ObjectIDFromHex(req.UserId)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id format")
	}

	newCard := s.drawCard()

	// 3. 扣钱 + 发货 (原子操作！)
	// 我们不查出来再更新，而是直接发指令给 Mongo，这样并发才安全
	cost := int64(global.ServerConfigObj.Game.GachaCost) // 读取配置的 160

	filter := bson.M{
		"_id":      oid,
		"diamonds": bson.M{"$gte": cost},
	} // 只要钻石够扣

	update := bson.M{
		"$inc":  bson.M{"diamonds": -cost},    // 扣钱
		"$push": bson.M{"inventory": newCard}, // 进背包
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updatedPlayer model.Player
	coll := s.MongoClient.Database("gacha").Collection("players")
	err = coll.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updatedPlayer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return &pb.GachaResponse{Code: 403, Msg: "钻石不足"}, nil
		}
		return nil, err
	}

	// 5. 异步同步缓存 (使用 s 注入的 RedisClient)
	go func(pID string, diamonds int64) {
		// 注意：异步任务建议使用 Background Context，防止主 Context 取消导致写入失败
		key := model.GetPlayerKey(pID)
		s.RedisClient.HSet(context.Background(), key, "diamonds", diamonds)
	}(req.UserId, updatedPlayer.Diamonds)

	return &pb.GachaResponse{
		Code:        200,
		Msg:         "抽卡成功",
		Items:       []string{newCard.Name},
		LastDiamond: int32(updatedPlayer.Diamonds),
	}, nil
}

// 辅助方法：封装抽卡核心随机逻辑
func (s *PlayerService) drawCard() model.Card {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	rate := r.Intn(10000)

	var card model.Card
	// 这里 gachaPool 应该是 Service 的成员变量或配置
	for _, rule := range gachaPool {
		if rate < rule.Threshold {
			card = rule.BaseCard
			break
		}
	}
	card.Level = r.Intn(5)
	card.GetTime = time.Now()
	return card
}

func (s *PlayerService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	var player model.Player

	filter := bson.M{"user_name": req.UserName}

	err := s.MongoClient.Database("gacha").Collection("players").FindOne(ctx, filter).Decode(&player)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return &pb.LoginResponse{Code: 404, Msg: "用户不存在"}, nil
		}
	}

	// 2. 校验密码 (实际重构应包含此步，假设 model 中有 Password 字段)
	if !utils.CheckPassword(req.Password, player.Password) {
		return &pb.LoginResponse{Code: 500, Msg: "密码错误"}, nil
	}

	pId := player.ID.Hex()
	key := model.GetPlayerKey(pId)

	// 3. Redis 预热 (使用 Pipeline 提高性能)
	// 注意：这里继续使用 ctx，因为登录必须等待预热完成或失败记录
	pipe := s.RedisClient.Pipeline()
	pipe.HSet(ctx, key, map[string]interface{}{
		"user_name": player.UserName, // 对应之前的字段名
		"diamonds":  player.Diamonds,
		"gold":      player.Gold,
	})
	pipe.Expire(ctx, key, time.Minute*30)

	if _, err := pipe.Exec(ctx); err != nil {
		// 预热失败仅记录日志，不阻断登录流程
		fmt.Printf("Redis 预热失败: %v\n", err)
	}

	token, _ := utils.GenerateToken(pId, player.UserName)

	return &pb.LoginResponse{
		Code:  0,
		Msg:   "登录成功",
		Token: token,
		// 返回玩家基本信息，减少前端后续请求
		UserId: pId,
	}, nil
}

func (s *PlayerService) GetPlayerProfile(ctx context.Context, playerID string) (map[string]string, error) {
	key := model.GetPlayerKey(playerID)
	result, err := global.Redis.HGetAll(ctx, key).Result()
	if err == nil && len(result) > 0 {
		return result, nil
	}

	return nil, fmt.Errorf("缓存失效，请重新登录(模拟)")
}
