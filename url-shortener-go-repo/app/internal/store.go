package shortener

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

var ErrNotFound = errors.New("not found")

type Store interface {
	Put(ctx context.Context, item LinkItem) error
	GetByCode(ctx context.Context, code string) (LinkItem, error)
	ListByOwner(ctx context.Context, ownerSub string) ([]LinkItem, error)
	Delete(ctx context.Context, code string) error
	IncrementClickCount(ctx context.Context, code string) error
}

type DynamoStore struct {
	client     *dynamodb.Client
	table      string
	ownerIndex string
}

func NewDynamoStore(ctx context.Context) (*DynamoStore, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	table := os.Getenv("TABLE_NAME")
	if table == "" {
		return nil, fmt.Errorf("TABLE_NAME is required")
	}
	ownerIndex := os.Getenv("OWNER_INDEX_NAME")
	if ownerIndex == "" {
		ownerIndex = "owner_sub-index"
	}
	return &DynamoStore{
		client:     dynamodb.NewFromConfig(cfg),
		table:      table,
		ownerIndex: ownerIndex,
	}, nil
}

func (s *DynamoStore) Put(ctx context.Context, item LinkItem) error {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}
	_, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(s.table),
		Item:                av,
		ConditionExpression: aws.String("attribute_not_exists(code)"),
	})
	return err
}

func (s *DynamoStore) GetByCode(ctx context.Context, code string) (LinkItem, error) {
	res, err := s.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.table),
		Key: map[string]types.AttributeValue{
			"code": &types.AttributeValueMemberS{Value: code},
		},
		ConsistentRead: aws.Bool(false),
	})
	if err != nil {
		return LinkItem{}, err
	}
	if res.Item == nil {
		return LinkItem{}, ErrNotFound
	}
	var item LinkItem
	if err := attributevalue.UnmarshalMap(res.Item, &item); err != nil {
		return LinkItem{}, err
	}
	return item, nil
}

func (s *DynamoStore) ListByOwner(ctx context.Context, ownerSub string) ([]LinkItem, error) {
	res, err := s.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(s.table),
		IndexName:              aws.String(s.ownerIndex),
		KeyConditionExpression: aws.String("owner_sub = :owner"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":owner": &types.AttributeValueMemberS{Value: ownerSub},
		},
	})
	if err != nil {
		return nil, err
	}
	items := make([]LinkItem, 0, len(res.Items))
	if err := attributevalue.UnmarshalListOfMaps(res.Items, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *DynamoStore) Delete(ctx context.Context, code string) error {
	_, err := s.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(s.table),
		Key: map[string]types.AttributeValue{
			"code": &types.AttributeValueMemberS{Value: code},
		},
	})
	return err
}

func (s *DynamoStore) IncrementClickCount(ctx context.Context, code string) error {
	_, err := s.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(s.table),
		Key: map[string]types.AttributeValue{
			"code": &types.AttributeValueMemberS{Value: code},
		},
		UpdateExpression: aws.String("ADD click_count :inc"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":inc": &types.AttributeValueMemberN{Value: "1"},
		},
	})
	return err
}

func (s *DynamoStore) PutWithTTL(ctx context.Context, item LinkItem, ttlDays int) error {
	item.CreatedAt = time.Now().UTC()
	item.ExpiresAt = time.Now().AddDate(0, 0, ttlDays).Unix()
	return s.Put(ctx, item)
}
