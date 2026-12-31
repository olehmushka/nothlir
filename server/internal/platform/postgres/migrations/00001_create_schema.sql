-- +goose Up
-- This fails when it is applied twice, so it also proves that the migrations are locked.
CREATE SCHEMA nothlir;
