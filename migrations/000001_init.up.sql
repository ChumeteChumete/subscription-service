-- Создаем таблицу подписок
CREATE TABLE IF NOT EXISTS subscriptions (
    id SERIAL PRIMARY KEY,
    service_name VARCHAR(255) NOT NULL,
    price INTEGER NOT NULL CHECK (price >= 0), -- стоимость в рублях, без копеек
    user_id UUID NOT NULL, -- ID пользователя
    start_date DATE NOT NULL, -- дата начала подписки (месяц и год)
    end_date DATE, -- опциональная дата окончания
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Индекс для быстрого поиска по user_id (для фильтрации)
CREATE INDEX idx_subscriptions_user_id ON subscriptions(user_id);

-- Индекс для быстрого поиска по service_name (для фильтрации)
CREATE INDEX idx_subscriptions_service_name ON subscriptions(service_name);

-- Индекс для поиска по датам (для расчета стоимости за период)
CREATE INDEX idx_subscriptions_dates ON subscriptions(start_date, end_date);