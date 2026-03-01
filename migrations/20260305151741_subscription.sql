-- +goose Up
create table if not exists subscriptions (
     id uuid primary key,
     service_name varchar(64) not null,
     price int not null,
     user_id uuid not null, -- foregin key?
     start_date date not null,
     expiration_date date,
     created_at timestamptz not null default now(),
     updated_at timestamptz not null default now()
);

-- +goose Down
drop table if exists subscriptions;
