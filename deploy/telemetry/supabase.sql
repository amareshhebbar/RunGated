create table if not exists public.rungated_pings (
  id bigint generated always as identity primary key,
  received_at timestamptz not null default now(),
  install_id text not null check (install_id ~ '^[0-9a-f]{32}$'),
  version text not null check (length(version) <= 40),
  edition text not null check (edition in ('free', 'enterprise')),
  os text not null check (length(os) <= 20),
  arch text not null check (length(arch) <= 20),
  decisions text not null check (length(decisions) <= 20),
  agents text not null check (length(agents) <= 20),
  models boolean not null default false
);

alter table public.rungated_pings enable row level security;

drop policy if exists "anyone can add a ping" on public.rungated_pings;
create policy "anyone can add a ping" on public.rungated_pings for insert to anon with check (true);

revoke all on public.rungated_pings from anon;
grant insert (install_id, version, edition, os, arch, decisions, agents, models) on public.rungated_pings to anon;

create or replace view public.rungated_weekly with (security_invoker = true) as
select
  date_trunc('week', received_at)::date as week,
  count(distinct install_id) as active_installs,
  count(distinct install_id) filter (where decisions not in ('0', '1 to 9')) as installs_with_real_use
from public.rungated_pings
group by 1
order by 1 desc;

revoke all on public.rungated_weekly from anon;
