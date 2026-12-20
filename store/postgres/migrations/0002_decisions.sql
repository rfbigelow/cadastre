-- The decision log: the owner's append-only ground truth (E6.3). Supersession
-- is derived from sequence order, never stored.
create table decisions (
    seq          bigint generated always as identity primary key,
    decided_at   timestamptz not null,
    kind         text not null check (kind in ('declare-estate', 'classify', 'adjudicate')),
    subject_kind text not null check (subject_kind in ('parcel', 'estate')),
    subject      text not null,              -- parcel full resource name or estate name
    fact_kind    text check (fact_kind in ('registered', 'rule')),  -- null: no fact
    fact         text not null default '',
    value        text not null default '',
    drift        text not null default '',
    fingerprint  text not null default '',
    outcome      text not null default '',
    reason       text not null default '',
    expiry       timestamptz,                -- null: no expiry
    check ((fact_kind is null) = (fact = ''))
);

-- Append-only guard (E6.3): reject UPDATE, DELETE, and TRUNCATE. Statement-level
-- triggers fire even when no row matches. A migration that must rewrite rows
-- has to drop these triggers explicitly, which review will flag.
create function decisions_append_only() returns trigger
language plpgsql as $$
begin
    raise exception 'decisions are append-only (E6.3): % is not allowed', tg_op;
end;
$$;

create trigger decisions_no_update_delete
    before update or delete on decisions
    for each statement execute function decisions_append_only();

create trigger decisions_no_truncate
    before truncate on decisions
    for each statement execute function decisions_append_only();
