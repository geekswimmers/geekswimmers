drop table if exists sign_in_attempt;
drop index if exists idx_user_confirmation;
alter table user_account drop column if exists password;
alter table user_account drop column if exists confirmation;
alter table user_account drop column if exists human_score;
