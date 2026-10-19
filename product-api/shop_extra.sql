-- 购物车 / 订单 / 询价 / 联系留言 扩展表
-- 运行：mysql -uroot -p123456 shop_db < shop_extra.sql

CREATE TABLE IF NOT EXISTS cart_item (
    id          BIGINT      NOT NULL AUTO_INCREMENT,
    user_id     BIGINT      NOT NULL,
    product_id  BIGINT      NOT NULL,
    quantity    INT         NOT NULL DEFAULT 1,
    create_time TIMESTAMP   NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP   NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_product (user_id, product_id),
    KEY idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS orders (
    id               BIGINT       NOT NULL AUTO_INCREMENT,
    order_no         VARCHAR(64)  NOT NULL,
    user_id          BIGINT       NOT NULL,
    status           VARCHAR(32)  NOT NULL DEFAULT 'pending',
    total_amount     DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    currency         VARCHAR(8)   NOT NULL DEFAULT 'USD',
    contact_name     VARCHAR(255) NOT NULL DEFAULT '',
    contact_email    VARCHAR(255) NOT NULL DEFAULT '',
    shipping_address TEXT,
    payment_provider VARCHAR(32)  NOT NULL DEFAULT '',
    payment_id       VARCHAR(255) NOT NULL DEFAULT '',
    paid_at          TIMESTAMP    NULL,
    create_time      TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP,
    update_time      TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_order_no (order_no),
    KEY idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS order_item (
    id         BIGINT       NOT NULL AUTO_INCREMENT,
    order_id   BIGINT       NOT NULL,
    product_id BIGINT       NOT NULL,
    name       VARCHAR(255) NOT NULL DEFAULT '',
    price      DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    currency   VARCHAR(8)   NOT NULL DEFAULT 'USD',
    quantity   INT          NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_order (order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS inquiry (
    id            BIGINT       NOT NULL AUTO_INCREMENT,
    user_id       BIGINT       NOT NULL,
    status        VARCHAR(32)  NOT NULL DEFAULT 'open',
    contact_email VARCHAR(255) NOT NULL DEFAULT '',
    note          TEXT,
    create_time   TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP,
    update_time   TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS inquiry_item (
    id         BIGINT       NOT NULL AUTO_INCREMENT,
    inquiry_id BIGINT       NOT NULL,
    product_id BIGINT       NOT NULL,
    name       VARCHAR(255) NOT NULL DEFAULT '',
    price      DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    currency   VARCHAR(8)   NOT NULL DEFAULT 'USD',
    quantity   INT          NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_inquiry (inquiry_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS contact_message (
    id        BIGINT       NOT NULL AUTO_INCREMENT,
    name      VARCHAR(255) NOT NULL DEFAULT '',
    email     VARCHAR(255) NOT NULL DEFAULT '',
    subject   VARCHAR(255) NOT NULL DEFAULT '',
    message   TEXT,
    handled   TINYINT(1)   NOT NULL DEFAULT 0,
    create_time TIMESTAMP  NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
