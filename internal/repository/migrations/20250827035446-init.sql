
-- +migrate Up
CREATE TABLE currency(
  id varchar(64),
  currency_id varchar(3),
  echange_rate float
);
-- +migrate Down
DROP TABLE currency;