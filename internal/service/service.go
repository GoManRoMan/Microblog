package service

import (
	"microblogvsroman/internal/models"
	"strconv"
	"strings"
	"sync"
)

type Service struct {
	mu sync.RWMutex

	usersByName map[string]*models.User
	usersByID   map[string]*models.User
	posts       []*models.Post
	postIndex   map[string]*models.Post

	nextUserID int
	nextPostID int
}

func New() *Service {
	return &Service{
		usersByName: make(map[string]*models.User),
		usersByID:   make(map[string]*models.User),
		postIndex:   make(map[string]*models.Post),
		posts:       make([]*models.Post, 0),
		nextUserID:  1,
		nextPostID:  1,
	}
}

func (s *Service) Register(username string) (*models.User, error) {
	name := strings.TrimSpace(username)
	if name == "" {
		return nil, ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.usersByName[name]; exists {
		return nil, ErrUserExists
	}

	user := &models.User{
		ID:       strconv.Itoa(s.nextUserID),
		Username: name,
	}
	s.nextUserID++
	s.usersByName[name] = user
	s.usersByID[user.ID] = user

	return copyUser(user), nil
}

func (s *Service) CreatePost(authorID, text string) (*models.Post, error) {
	author := strings.TrimSpace(authorID)
	body := strings.TrimSpace(text)
	if author == "" || body == "" {
		return nil, ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.usersByID[author]; !exists {
		return nil, ErrUserNotFound
	}

	post := &models.Post{
		ID:       strconv.Itoa(s.nextPostID),
		AuthorID: author,
		Text:     body,
		Likes:    make([]string, 0),
	}
	s.nextPostID++
	s.posts = append(s.posts, post)
	s.postIndex[post.ID] = post

	return copyPost(post), nil
}

func (s *Service) Feed() []*models.Post {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Post, 0, len(s.posts))
	for _, post := range s.posts {
		result = append(result, copyPost(post))
	}

	return result
}

func (s *Service) LikePost(postID, userID string) (*models.Post, error) {
	pID := strings.TrimSpace(postID)
	uID := strings.TrimSpace(userID)
	if pID == "" || uID == "" {
		return nil, ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.usersByID[uID]; !exists {
		return nil, ErrUserNotFound
	}

	post, exists := s.postIndex[pID]
	if !exists {
		return nil, ErrPostNotFound
	}

	for _, liker := range post.Likes {
		if liker == uID {
			return nil, ErrAlreadyLiked
		}
	}

	post.Likes = append(post.Likes, uID)
	return copyPost(post), nil
}

func copyUser(user *models.User) *models.User {
	return &models.User{
		ID:       user.ID,
		Username: user.Username,
	}
}

func copyPost(post *models.Post) *models.Post {
	likes := make([]string, len(post.Likes))
	copy(likes, post.Likes)

	return &models.Post{
		ID:       post.ID,
		AuthorID: post.AuthorID,
		Text:     post.Text,
		Likes:    likes,
	}
}
