DROP DATABASE IF EXISTS shop_db;
CREATE DATABASE shop_db CHARACTER SET utf8mb4;
USE shop_db;

CREATE TABLE category (
    id BIGINT NOT NULL AUTO_INCREMENT,
    name VARCHAR(128) NOT NULL DEFAULT '',
    slug VARCHAR(128) NOT NULL DEFAULT '',
    image VARCHAR(512) NOT NULL DEFAULT '',
    sort INT NOT NULL DEFAULT 0,
    create_time TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY slug_unique (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE product (
    id BIGINT NOT NULL AUTO_INCREMENT,
    category_id BIGINT NOT NULL DEFAULT 0,
    name VARCHAR(255) NOT NULL DEFAULT '',
    slug VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT,
    price DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    currency VARCHAR(8) NOT NULL DEFAULT 'USD',
    image VARCHAR(512) NOT NULL DEFAULT '',
    gallery TEXT,
    stock INT NOT NULL DEFAULT 0,
    featured TINYINT(1) NOT NULL DEFAULT 0,
    create_time TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY slug_unique (slug),
    KEY idx_category (category_id),
    KEY idx_featured (featured)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO category (name, slug, image, sort) VALUES
('Home & Kitchen', 'home', '/uploads/products/cat_home.png', 1),
('Electronics',   'electronics', '/uploads/products/cat_electronics.png', 2),
('Fashion',       'fashion', '/uploads/products/cat_fashion.png', 3),
('Outdoor & Sports','outdoor', '/uploads/products/cat_outdoor.png', 4),
('Beauty & Care', 'beauty', '/uploads/products/cat_beauty.png', 5),
('Toys & Gifts',  'toys', '/uploads/products/cat_toys.png', 6);

INSERT INTO product (category_id, name, slug, description, price, currency, image, gallery, stock, featured) VALUES
(1, 'Ceramic Coffee Mug Set', 'ceramic-coffee-mug-set', 'A set of two matte pastel ceramic mugs, perfect for morning coffee or tea. Microwave and dishwasher safe.', 19.90, 'USD', '/uploads/products/prod_mug.png', '["/uploads/products/prod_mug.png","/uploads/products/cat_home.png","/uploads/products/prod_bottle.png"]', 200, 1),
(1, 'Soy Scented Candle', 'soy-scented-candle', 'Hand-poured natural soy wax candle with wooden lid. 40-hour clean burn, vanilla & sandalwood.', 12.50, 'USD', '/uploads/products/prod_candle.png', '["/uploads/products/prod_candle.png","/uploads/products/cat_home.png","/uploads/products/prod_mug.png"]', 320, 0),
(2, 'Wireless Bluetooth Earbuds', 'wireless-bluetooth-earbuds', 'Lightweight true-wireless earbuds with 28h battery, IPX5 waterproof and low-latency game mode.', 29.99, 'USD', '/uploads/products/prod_earbuds.png', '["/uploads/products/prod_earbuds.png","/uploads/products/cat_electronics.png","/uploads/products/prod_watch.png"]', 500, 1),
(2, 'Smart Fitness Watch', 'smart-fitness-watch', '1.8" AMOLED smart watch with heart-rate, SpO2, sleep tracking and 7-day battery.', 45.00, 'USD', '/uploads/products/prod_watch.png', '["/uploads/products/prod_watch.png","/uploads/products/cat_electronics.png","/uploads/products/prod_earbuds.png"]', 260, 0),
(3, 'Canvas Tote Shopping Bag', 'canvas-tote-shopping-bag', 'Heavy-duty 12oz cotton canvas tote, reinforced handles, eco-friendly everyday carry.', 9.90, 'USD', '/uploads/products/prod_tote.png', '["/uploads/products/prod_tote.png","/uploads/products/cat_fashion.png","/uploads/products/prod_roller.png"]', 800, 1),
(4, 'Insulated Water Bottle', 'insulated-water-bottle', 'Double-wall vacuum stainless steel bottle keeps drinks cold 24h / hot 12h. 750ml.', 16.80, 'USD', '/uploads/products/prod_bottle.png', '["/uploads/products/prod_bottle.png","/uploads/products/cat_outdoor.png","/uploads/products/prod_mug.png"]', 600, 1),
(5, 'Jade Facial Roller', 'jade-facial-roller', '100% natural jade roller & gua sha set for lymphatic massage and skincare absorption.', 14.20, 'USD', '/uploads/products/prod_roller.png', '["/uploads/products/prod_roller.png","/uploads/products/cat_beauty.png","/uploads/products/prod_tote.png"]', 420, 0),
(6, 'Wooden Brain Teaser Puzzle', 'wooden-brain-teaser-puzzle', 'Hand-crafted natural wood 3D puzzle, a relaxing gift for all ages.', 11.30, 'USD', '/uploads/products/prod_puzzle.png', '["/uploads/products/prod_puzzle.png","/uploads/products/cat_toys.png","/uploads/products/prod_tote.png"]', 350, 0);
