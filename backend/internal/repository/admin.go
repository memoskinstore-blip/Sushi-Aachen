package repository

import (
	"sushi-backend/internal/model"
	"database/sql"
	"time"

	"golang.org/x/crypto/bcrypt"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// AdminRepository 管理员仓储（PostgreSQL实现）
type AdminRepository struct {
	db *sql.DB
}

func NewAdminRepository(db *sql.DB) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) Create(req *model.AdminLoginRequest) (*model.Admin, error) {
	// 检查用户名是否存在
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM admins WHERE username = $1", req.Username).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrUsernameExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, err
	}

	admin := &model.Admin{
		ID:        uuid.New().String(),
		Username:  req.Username,
		Password:  string(hashedPassword),
		Role:      model.AdminRoleAdmin,
		CreatedAt: time.Now(),
	}

	err = r.db.QueryRow(`
		INSERT INTO admins (id, username, password_hash, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, admin.ID, admin.Username, string(hashedPassword), admin.Role, admin.CreatedAt).Scan(&admin.ID)

	if err != nil {
		return nil, err
	}

	return admin, nil
}

func (r *AdminRepository) FindByUsername(username string) *model.Admin {
	admin := &model.Admin{}

	err := r.db.QueryRow(`
		SELECT id, username, password_hash, role, created_at, last_login
		FROM admins WHERE username = $1
	`, username).Scan(
		&admin.ID, &admin.Username, &admin.Password, 
		&admin.Role, &admin.CreatedAt, &admin.LastLogin,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	return admin
}

func (r *AdminRepository) FindByID(id string) *model.Admin {
	admin := &model.Admin{}

	err := r.db.QueryRow(`
		SELECT id, username, password_hash, role, created_at, last_login
		FROM admins WHERE id = $1
	`, id).Scan(
		&admin.ID, &admin.Username, &admin.Password, 
		&admin.Role, &admin.CreatedAt, &admin.LastLogin,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	return admin
}

func (r *AdminRepository) ValidatePassword(admin *model.Admin, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(password))
	return err == nil
}

func (r *AdminRepository) UpdateLastLogin(adminID string) error {
	_, err := r.db.Exec("UPDATE admins SET last_login = NOW() WHERE id = $1", adminID)
	return err
}

func (r *AdminRepository) List() ([]*model.Admin, error) {
	rows, err := r.db.Query(`
		SELECT id, username, password_hash, role, created_at, last_login
		FROM admins ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var admins []*model.Admin
	for rows.Next() {
		admin := &model.Admin{}
		if err := rows.Scan(
			&admin.ID, &admin.Username, &admin.Password, 
			&admin.Role, &admin.CreatedAt, &admin.LastLogin,
		); err != nil {
			return nil, err
		}
		admins = append(admins, admin)
	}

	return admins, nil
}

func (r *AdminRepository) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM admins WHERE id = $1", id)
	return err
}