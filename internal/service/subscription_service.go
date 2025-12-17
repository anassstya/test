package service

import (
	"errors"
	"log"

	"time"

	"github.com/anassstya/subscriptions-service/internal/model"
	"github.com/anassstya/subscriptions-service/internal/repository"
	"github.com/google/uuid"
)

type SubscriptionService interface {
	Create(subscription *model.Subscription) error
	GetByID(id uuid.UUID) (*model.Subscription, error)
	Update(subscription *model.Subscription) error
	Delete(id uuid.UUID) error
	List() ([]model.Subscription, error)
	Total(userID *uuid.UUID, serviceName *string, from, to time.Time) (int, error)
}

type subscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) Create(sub *model.Subscription) error {
	log.Printf(
		"Service: create subscription service=%s user=%s price=%d",
		sub.ServiceName, sub.UserID, sub.Price,
	)

	return s.repo.Create(sub)
}

func (s *subscriptionService) GetByID(id uuid.UUID) (*model.Subscription, error) {
	log.Printf("Service: get subscription by id=%s", id)

	return s.repo.GetByID(id)
}

func (s *subscriptionService) Update(sub *model.Subscription) error {
	log.Printf("Service: update subscription id=%s", sub.ID)

	sub.UpdatedAt = time.Now()
	return s.repo.Update(sub)
}

func (s *subscriptionService) Delete(id uuid.UUID) error {
	log.Printf("Service: delete subscription id=%s", id)

	return s.repo.Delete(id)
}

func (s *subscriptionService) List() ([]model.Subscription, error) {
	log.Println("Service: listing all subscriptions")
	return s.repo.List(nil, nil)
}

func (s *subscriptionService) Total(
	userID *uuid.UUID,
	serviceName *string,
	from, to time.Time,
) (int, error) {

	log.Printf(
		"Service: calculate total userID=%v service=%v from=%s to=%s",
		userID, serviceName, from.Format("2006-01"), to.Format("2006-01"),
	)

	if from.After(to) {
		log.Printf(
			"Service error: invalid period from=%s to=%s",
			from, to,
		)
		return 0, errors.New("from date must be before to date")
	}

	return s.repo.Total(userID, serviceName, from, to)
}
