Here's a comprehensive `README.md` file tailored to the project description you provided:

---

# 1337b04rd 🧵

A minimalist, anonymous imageboard built for hackers, by hackers — no registration, just pure chaos and ASCII art vibes, powered by Go, PostgreSQL, S3, and a sprinkle of old-school charm.

> *"The Web was cool before it was social."*
> — A hacker, probably

## 🔍 Overview

**1337b04rd** is a simplified version of an imageboard forum (like early 4chan or Futaba Channel) with no user accounts, no fluff, and lots of hacker spirit. Users can post text and images anonymously, with avatars powered by the [Rick and Morty API](https://rickandmortyapi.com/). Your job is to implement the backend in Go, using clean architecture principles and modern web development tools.

---

## 📚 Learning Objectives

By completing this project, you will:

* Design a scalable **REST API**
* Implement **authentication using cookies**
* Integrate **S3-compatible** storage for image handling
* Use **SQL with PostgreSQL** effectively
* Apply **Hexagonal Architecture**
* Implement **logging** and error handling
* Write **unit tests** (with ≥20% coverage)
* Build basic **frontend integration**
* Understand **concurrency** principles

---

## 🔧 Build & Run

### ✅ Requirements

* Go 1.21+
* PostgreSQL
* Internet access (for Rick & Morty API)

### 🏗️ Build

```bash
$ go build -o 1337b04rd ./cmd/1337b04rd
```

### 🚀 Run

```bash
$ ./1337b04rd --port=8080
```

If an error occurs (e.g., invalid flags or DB unreachable), the app must exit with a clear message and non-zero status.

---

## 🛣️ API Endpoints

The following HTTP routes are available in the `1337b04rd` backend:

### 📝 Posts

* `GET /posts` – Returns a list of all unarchived posts.
* `GET /posts/archive` – Returns a list of archived posts.
* `GET /posts/archive/{post_id}` – Archives a post by `post_id`.
* `GET /posts/create` – Displays the post creation page/form.
* `GET /posts/{post_id}` – Displays a single post with its comments.
* `POST /posts` – Creates a new post.

### 💬 Comments

* `POST /posts/{post_id}/comments` – Creates a new comment on a specific post.
* `POST /comments` – Creates a comment (alternative/general endpoint).

### ⚙️ User Settings

* `GET /settings` – Returns the current user's settings page.
* `POST /user/change-name` – Allows the user to change their display name (sets session name via cookie).

---

## 🛠️ Features

* ✅ Anonymous posting (no sign-up!)
* ✅ Upload images via own S3 implementation
* ✅ Rick & Morty avatar per session
* ✅ Post and comment support
* ✅ Session cookies
* ✅ Basic frontend (provided)
* ✅ Unit tests with at least **20% coverage**
* ✅ Hexagonal Architecture
* ✅ Graceful error handling
* ✅ Concurrency-safe handlers

---

## 🧱 Architecture: Hexagonal (Ports & Adapters)

Your app must cleanly separate:

* **Domain Layer**: Core logic like `Post`, `Comment`, `Session`, etc.
* **Adapters**:

  * PostgreSQL (store/retrieve posts/comments)
  * S3 (image storage)
  * Rick & Morty API (avatars)
* **Interface Layer**:

  * HTTP handlers
  * Middleware (auth/session)
  * Router (e.g., `net/http` + `chi` or raw `mux`)

This design ensures testability and makes the system flexible for future integrations.

## 📚 Resources

* [Hexagonal Architecture](https://alistair.cockburn.us/hexagonal-architecture/)
* [PostgreSQL Docs](https://www.postgresql.org/docs/)
* [RFC 6265 – HTTP Cookies](https://datatracker.ietf.org/doc/html/rfc6265)
* [Middleware in Go](https://www.alexedwards.net/blog/making-and-using-middleware)
* [Rick and Morty API](https://rickandmortyapi.com/)

---

## 🖼 ASCII Mood

```txt
  ╱|、
(˚ˎ 。7  
 |、˜〵          
じしˍ,)ノ
1337b04rd 4L1F3 🤘
```

---

## ✍️ Authors

This is a student project built as part of the **Alem Platform Foundation**.

## 📄 License

This project is licensed under the [MIT License](LICENSE).
