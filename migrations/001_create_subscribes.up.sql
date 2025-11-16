CREATE TABLE subscribes (
    id SERIAL PRIMARY KEY,
    service_name VARCHAR(255) NOT NULL,
    price INTEGER NOT NULL CHECK (price >= 0),
    user_id UUID NOT NULL,
    start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    end_date TIMESTAMP WITH TIME ZONE
);
    
    -- Индексы для часто используемых полей
    CREATE INDEX idx_subscriptions_user_id ON subscribes(user_id);
    CREATE INDEX idx_subscriptions_service_name ON subscribes(service_name);
    CREATE INDEX idx_subscriptions_start_date ON subscribes(start_date);
    
    -- Комбинированные индексы для частых запросов
    CREATE INDEX idx_subscriptions_user_service ON subscribes(user_id, service_name);
    
