package repository

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID        string
	UserID    string
	Product   string
	Quantity  int32
	Price     float64
	Status    string
	CreatedAt time.Time
}

type OrderRepository struct {
	DB *sql.DB
}

func (r *OrderRepository) Create(
	userID string,
	product string,
	quantity int32,
	price float64,
) (*Order, error) {
	// Generate a natural idempotency key based on order details
	data := fmt.Sprintf("%s|%s|%d|%.2f", userID, product, quantity, price)
	hash := sha256.Sum256([]byte(data))
	idempotencyKey := fmt.Sprintf("%x", hash)

	tx, err := r.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var orderID string
	err = tx.QueryRow(`SELECT order_id FROM idempotency_keys WHERE key = $1`, idempotencyKey).Scan(&orderID)
	if err == nil {
		// Found existing order (duplicate request)
		row := tx.QueryRow(
			`SELECT id, user_id, product_name, quantity, price, status, created_at 
			 FROM orders WHERE id=$1`,
			orderID,
		)

		order := &Order{}
		err := row.Scan(
			&order.ID,
			&order.UserID,
			&order.Product,
			&order.Quantity,
			&order.Price,
			&order.Status,
			&order.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		return order, nil
	} else if err != sql.ErrNoRows {
		return nil, err
	}

	id := uuid.New().String()
	status := "CREATED"

	_, err = tx.Exec(
		`INSERT INTO orders 
		(id, user_id, product_name, quantity, price, status) 
		VALUES ($1, $2, $3, $4, $5, $6)`,
		id, userID, product, quantity, price, status,
	)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(
		`INSERT INTO idempotency_keys (key, order_id) VALUES ($1, $2)`,
		idempotencyKey, id,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &Order{
		ID:       id,
		UserID:   userID,
		Product:  product,
		Quantity: quantity,
		Price:    price,
		Status:   status,
	}, nil
}

func (r *OrderRepository) Get(id string) (*Order, error) {

	row := r.DB.QueryRow(
		`SELECT id, user_id, product_name, quantity, price, status, created_at 
		 FROM orders WHERE id=$1`,
		id,
	)

	order := &Order{}

	err := row.Scan(
		&order.ID,
		&order.UserID,
		&order.Product,
		&order.Quantity,
		&order.Price,
		&order.Status,
		&order.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return order, nil
}
