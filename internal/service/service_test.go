package service

import "testing"

func TestRegister(t *testing.T) {
	svc := New()

	tests := []struct {
		name     string
		username string
		wantErr  error
	}{
		{name: "ok", username: "alice"},
		{name: "empty username", username: "   ", wantErr: ErrInvalidInput},
		{name: "duplicate", username: "alice", wantErr: ErrUserExists},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			user, err := svc.Register(tt.username)
			if err != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil {
				if user == nil {
					t.Fatal("expected user, got nil")
				}
				if user.ID == "" {
					t.Fatal("expected non-empty user id")
				}
			}
		})
	}
}

func TestCreatePostAndFeed(t *testing.T) {
	svc := New()
	user, err := svc.Register("bob")
	if err != nil {
		t.Fatalf("register user: %v", err)
	}

	post, err := svc.CreatePost(user.ID, "hello world")
	if err != nil {
		t.Fatalf("create post: %v", err)
	}
	if post.AuthorID != user.ID {
		t.Fatalf("expected author id %q, got %q", user.ID, post.AuthorID)
	}

	feed := svc.Feed()
	if len(feed) != 1 {
		t.Fatalf("expected 1 post in feed, got %d", len(feed))
	}
	if feed[0].Text != "hello world" {
		t.Fatalf("expected text %q, got %q", "hello world", feed[0].Text)
	}
}

func TestCreatePostValidation(t *testing.T) {
	svc := New()
	user, err := svc.Register("carol")
	if err != nil {
		t.Fatalf("register user: %v", err)
	}

	tests := []struct {
		name     string
		authorID string
		text     string
		wantErr  error
	}{
		{name: "empty author", authorID: "", text: "text", wantErr: ErrInvalidInput},
		{name: "empty text", authorID: user.ID, text: " ", wantErr: ErrInvalidInput},
		{name: "unknown author", authorID: "999", text: "text", wantErr: ErrUserNotFound},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreatePost(tt.authorID, tt.text)
			if err != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestLikePost(t *testing.T) {
	svc := New()
	author, err := svc.Register("author")
	if err != nil {
		t.Fatalf("register author: %v", err)
	}
	liker, err := svc.Register("liker")
	if err != nil {
		t.Fatalf("register liker: %v", err)
	}
	post, err := svc.CreatePost(author.ID, "post")
	if err != nil {
		t.Fatalf("create post: %v", err)
	}

	updated, err := svc.LikePost(post.ID, liker.ID)
	if err != nil {
		t.Fatalf("like post: %v", err)
	}
	if len(updated.Likes) != 1 || updated.Likes[0] != liker.ID {
		t.Fatalf("unexpected likes: %+v", updated.Likes)
	}

	_, err = svc.LikePost(post.ID, liker.ID)
	if err != ErrAlreadyLiked {
		t.Fatalf("expected %v, got %v", ErrAlreadyLiked, err)
	}
}

func TestLikePostValidation(t *testing.T) {
	svc := New()
	user, err := svc.Register("dave")
	if err != nil {
		t.Fatalf("register user: %v", err)
	}
	post, err := svc.CreatePost(user.ID, "post")
	if err != nil {
		t.Fatalf("create post: %v", err)
	}

	tests := []struct {
		name   string
		postID string
		userID string
		want   error
	}{
		{name: "empty post id", postID: "", userID: user.ID, want: ErrInvalidInput},
		{name: "empty user id", postID: post.ID, userID: "", want: ErrInvalidInput},
		{name: "unknown user", postID: post.ID, userID: "404", want: ErrUserNotFound},
		{name: "unknown post", postID: "404", userID: user.ID, want: ErrPostNotFound},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.LikePost(tt.postID, tt.userID)
			if err != tt.want {
				t.Fatalf("expected error %v, got %v", tt.want, err)
			}
		})
	}
}
