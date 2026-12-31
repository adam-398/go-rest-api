# go-rest-api

A simple Go API project to connect an app to an example Postgres database running in Podman, with step-by-step instructions in docs. The API stores lists and items in those lists.

## Endpoints

| Method | Path | What it does |
|---|---|---|
| GET | /lists | Get all lists |
| POST | /lists | Create a list |
| DELETE | /lists/{id} | Delete a list and its items |
| GET | /lists/{id}/items | Get the items in a list |
| POST | /lists/{id}/items | Add an item to a list |
| DELETE | /items/{id} | Delete an item |
