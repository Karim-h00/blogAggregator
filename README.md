# Blog Aggregator

A robust, type-safe RSS feed management service built with **Go** and **PostgreSQL**. This application allows users to register accounts, add RSS feeds, and create "follows" to track content across the web in a centralized database.

## Technical Highlights

* **Type-Safe SQL:** Utilizes [sqlc](https://sqlc.dev/) to generate compile-time safe Go code from raw SQL queries, eliminating runtime database errors.
* **Database Migrations:** Managed via [goose](https://github.com/pressly/goose) to ensure version-controlled schema evolution and environment parity.
* **Relational Design:** Features a structured PostgreSQL schema handling many-to-many relationships between users and feeds.
* **Middleware Architecture:** Implements custom middleware for API key authentication and request logging.
* **RSS Parsing:** decoding XML to transform raw RSS data into structured JSON for API consumption.

## 🛠 Tech Stack

* **Language:** Go (Golang)
* **Database:** PostgreSQL
* **Tools:** sqlc (SQL Compiler), goose (Migrations)
* **Architecture:** RESTful API

### Prerequisites
* Go 1.20+
* PostgreSQL instance