create table sessions (
    id uuid primary key default gen_random_uuid(),
    name varchar(150) not null,
    avatar_url text not null
);