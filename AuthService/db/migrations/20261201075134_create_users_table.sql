-- +goose Up
create table employee (
    id serial primary key,
    username varchar(225) not null,
    email varchar(225) unique not null 
);


-- +goose Down
drop table users;
