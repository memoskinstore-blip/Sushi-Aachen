package repository

import (
	"database/sql"
	"fmt"
	"sushi-backend/internal/model"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// UserRepository 用户仓储（PostgreSQL实现）
type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(req *model.RegisterRequest) (*model.User, error) {
	// 检查邮箱是否存在
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM users WHERE email = $1", req.Email).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrEmailExists
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:     req.Email,
		Name:      req.Name,
		Phone:     req.Phone,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	var lastID int64
	err = r.db.QueryRow(`
		INSERT INTO users (email, name, password_hash, phone, preferred_language, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING id
	`, user.Email, user.Name, string(hashedPassword), user.Phone, "de", user.CreatedAt).Scan(&lastID)

	if err != nil {
		return nil, err
	}
	user.ID = fmt.Sprintf("%d", lastID)
	return user, nil
}

func (r *UserRepository) FindByEmail(email string) *model.User {
	user := &model.User{}

	err := r.db.QueryRow(`
		SELECT id, email, name, password_hash, phone, preferred_language, created_at, updated_at
		FROM users WHERE email = $1
	`, email).Scan(
		&user.ID, &user.Email, &user.Name, &user.Password,
		&user.Phone, &user.PreferredLanguage, &user.CreatedAt, &user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	return user
}

func (r *UserRepository) FindByID(id string) *model.User {
	user := &model.User{}

	err := r.db.QueryRow(`
		SELECT id, email, name, password_hash, phone, preferred_language, created_at, updated_at
		FROM users WHERE id = $1
	`, id).Scan(
		&user.ID, &user.Email, &user.Name, &user.Password,
		&user.Phone, &user.PreferredLanguage, &user.CreatedAt, &user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	return user
}

func (r *UserRepository) ValidatePassword(user *model.User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err == nil
}

func (r *UserRepository) Update(user *model.User) error {
	_, err := r.db.Exec(`
		UPDATE users SET name = $1, phone = $2, preferred_language = $3, updated_at = NOW()
		WHERE id = $4
	`, user.Name, user.Phone, user.PreferredLanguage, user.ID)
	return err
}

func (r *UserRepository) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = $1", id)
	return err
}
