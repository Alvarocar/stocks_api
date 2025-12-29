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

create table stock (
	id int GENERATED ALWAYS AS IDENTITY PRIMARY key,
	ticker char(6) not null,
	company varchar(200) not null,
	action action_type not null,
	target_from DECIMAL(12, 2),
	target_to DECIMAL(12, 2),
	rating_from rating_type,
	rating_to rating_type,
	time TIMESTAMP WITH TIME ZONE NOT null
);

CREATE TABLE stock_recommendation (
    id              int GENERATED ALWAYS AS IDENTITY PRIMARY key,
    stock_id        int,
    final_score     NUMERIC(5,2),
    scored_at       TIMESTAMP DEFAULT now(),
    CONSTRAINT fk_stock_recommendation_stock FOREIGN KEY (stock_id) REFERENCES stock(id)
);
