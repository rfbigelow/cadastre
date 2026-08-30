-- Ground-truth stream storage for first-survey: surveys, coverage, the
-- observation change-log, and raw payloads. Projections (register, findings,
-- scores) arrive in later changes as separate, rebuildable tables (E6.4).

create table surveys (
    started_at  timestamptz primary key,
    ingested_at timestamptz not null default now()
);

create table coverage (
    survey_started_at timestamptz not null references surveys (started_at),
    source            text not null,
    scope             text not null,
    status            text not null check (status in ('covered', 'failed')),
    primary key (survey_started_at, source, scope)
);

-- Change-log: one row per fact value valid over an interval of survey time.
-- valid_to is null while the value is current (S2.19).
create table fact_log (
    id         bigint generated always as identity primary key,
    subject    text not null,
    fact       text not null,
    value      text not null,
    source     text not null,
    scope      text not null,
    valid_from timestamptz not null,
    valid_to   timestamptz,
    check (valid_to is null or valid_to > valid_from)
);

create unique index fact_log_open_uq on fact_log (subject, fact) where valid_to is null;
create index fact_log_subject_idx on fact_log (subject, fact, valid_from);

create table raw_payloads (
    survey_started_at timestamptz not null references surveys (started_at),
    subject           text not null,
    source            text not null,
    payload           jsonb not null,
    primary key (survey_started_at, subject)
);
