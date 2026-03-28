Go Outbox - Quick Start
=======================

Prerequisites: Docker Desktop (or Docker Engine + Compose plugin) installed and running.


1. BUILD AND START EVERYTHING
------------------------------
From the project root, run:

    docker compose up -d --build

This builds the app image and starts PostgreSQL, Redis, and the app container.
PostgreSQL is initialized automatically from database.sql on first run.
The app waits for both databases to be healthy before starting.


2. ATTACH TO THE APP CONTAINER (interactive console)
------------------------------------------------------
The app reads single keypresses from the terminal:
  n / N  — create a new order
  q / Q  — quit

To attach your terminal to the running app:

    docker attach app

To detach without stopping the app use the escape sequence:  Ctrl+P  then  Ctrl+Q


3. ALTERNATIVE: OPEN A SHELL INSIDE THE APP CONTAINER
-------------------------------------------------------
    docker compose exec app sh


4. VIEW LOGS
-------------
    docker compose logs -f app
    docker compose logs -f          # all services


5. STOP EVERYTHING
-------------------
    docker compose down

To also remove stored data volumes (PostgreSQL and Redis data):

    docker compose down -v


6. REBUILD AFTER CODE CHANGES
-------------------------------
    docker compose up -d --build app
