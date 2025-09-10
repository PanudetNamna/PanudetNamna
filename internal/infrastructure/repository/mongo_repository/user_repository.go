package mongoRepository

import (
	"7hunter-test/internal/domain"
	"7hunter-test/internal/util"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

type mongoRepo struct {
	col *mongo.Collection
}

var _ domain.IUserRepository = new(mongoRepo)

func NewmongoRepo(col *mongo.Collection) *mongoRepo {
	return &mongoRepo{col: col}
}

func (r *mongoRepo) Create(ctx context.Context, user *domain.User) error {
	_, err := r.col.InsertOne(ctx, user)
	if err != nil {
		util.ZapError(ctx, "repo create user error", zap.Error(err), zap.String("email", user.Email))
		return err
	}
	return nil
}

func (r *mongoRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		util.ZapError(ctx, "repo get by id error", zap.Error(err), zap.String("id", id))
		return nil, err
	}
	return &user, nil
}

func (r *mongoRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.col.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil && err != mongo.ErrNoDocuments {
		util.ZapError(ctx, "repo get by email error", zap.Error(err), zap.String("email", email))
		return nil, err
	}

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &user, nil
}

func (r *mongoRepo) List(ctx context.Context) ([]*domain.User, error) {
	cursor, err := r.col.Find(ctx, bson.M{})
	if err != nil {
		util.ZapError(ctx, "repo list error", zap.Error(err))
		return nil, err
	}
	var users []*domain.User
	for cursor.Next(ctx) {
		var user domain.User
		cursor.Decode(&user)
		users = append(users, &user)
	}
	return users, nil
}

func (r *mongoRepo) Update(ctx context.Context, user *domain.User) error {
	update := bson.M{"$set": bson.M{"name": user.Name, "email": user.Email}}
	_, err := r.col.UpdateOne(ctx, bson.M{"_id": user.ID}, update)
	if err != nil {
		util.ZapError(ctx, "repo update error", zap.Error(err), zap.String("id", user.ID))
		return err
	}
	return nil
}

func (r *mongoRepo) Delete(ctx context.Context, id string) error {
	_, err := r.col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		util.ZapError(ctx, "repo delete error", zap.Error(err), zap.String("id", id))
		return err
	}
	return nil
}

func (r *mongoRepo) Count(ctx context.Context) (int64, error) {
	count, err := r.col.CountDocuments(ctx, bson.M{})
	if err != nil {
		util.ZapError(ctx, "repo count error", zap.Error(err))
		return 0, err
	}
	return count, nil
}
