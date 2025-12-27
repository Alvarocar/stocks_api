-- db/schema/001_schema.sql
CREATE TYPE action_type AS ENUM (
    'downgraded by',
    'initiated by',
    'target set by',
    'upgraded by',
    'target raised by',
    'reiterated by',
    'target lowered by'
);

CREATE TYPE rating_type AS ENUM (
    'Positive',
    'Outperformer',
    'Sector Perform',
    'Hold',
    'Speculative Buy',
    'Overweight',
    'Cautious',
    'Sell',
    'Market Outperform',
    'Underperform',
    'Outperform',
    'Market Perform',
    'In-Line',
    'Sector Outperform',
    'Buy',
    'Equal Weight',
    'Strong-Buy',
    'Underweight',
    'Neutral'
);

CREATE TABLE company (
    id int PRIMARY KEY,
    name VARCHAR(200)
);

CREATE TABLE ticker (
    id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    symbol char(6),
    company_id int,
    CONSTRAINT fk_ticker_company FOREIGN KEY (company_id) REFERENCES company(id)
);

CREATE TABLE price_target_event (
    id int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ticker_id int NOT NULL,
    action action_type NOT NULL,
    target_from DECIMAL(12, 2),
    target_to DECIMAL(12, 2),
    rating_from rating_type,
    rating_to rating_type,
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    CONSTRAINT fk_price_target_event_ticker FOREIGN KEY (ticker_id) REFERENCES ticker(id)
);