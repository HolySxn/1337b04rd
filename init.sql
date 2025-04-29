create table sessions (
    id uuid primary key default gen_random_uuid(),
    name varchar(150) not null,
    avatar_url text not null
);

create table posts (
    id uuid primary key default gen_random_uuid(),
    title varchar(150) not null,
    content text not null,
    file_url text,
    archived boolean default false,
    session_id uuid references sessions(id)
);

create table comments (
    id uuid primary key default gen_random_uuid(),
    content text not null,
    created_at timestamp with time zone default now(),
    post_id uuid references posts(id),
    session_id uuid references sessions(id)
);

