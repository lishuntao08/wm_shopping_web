-- 仅更新 product 新增字段，不动其它表（避免 DROP 清空 cart/orders）。
-- 运行：mysql -uroot -p123456 shop_db --default-character-set=utf8mb4 < seed_extra.sql

UPDATE product SET
  video = '/uploads/products/demo.mp4',
  params = '[{"key":"品牌","value":"LUMORA"},{"key":"材质","value":"陶瓷"},{"key":"容量","value":"350ml/只"},{"key":"适用","value":"微波炉/洗碗机可用"},{"key":"产地","value":"中国"},{"key":"套装","value":"2只装"}]',
  specs = '[{"name":"容量","options":[{"label":"1L","price":0},{"label":"3L","price":6.00}]},{"name":"颜色","options":[{"label":"雾蓝","price":0},{"label":"奶油白","price":0},{"label":"薄荷绿","price":0}]}]',
  detail_images = '["/uploads/products/prod_mug.png","/uploads/products/cat_home.png","/uploads/products/prod_bottle.png"]'
WHERE id = 1;

UPDATE product SET
  params = '[{"key":"品牌","value":"LUMORA"},{"key":"材质","value":"天然大豆蜡"},{"key":"燃烧时长","value":"约40小时"},{"key":"香调","value":"香草 & 檀香"},{"key":"产地","value":"中国"}]',
  specs = '[{"name":"香型","options":[{"label":"香草檀香","price":0},{"label":"薰衣草","price":0},{"label":"无火香薰","price":0}]},{"name":"规格","options":[{"label":"200g","price":0},{"label":"400g","price":5.00}]}]',
  detail_images = '["/uploads/products/prod_candle.png","/uploads/products/cat_home.png","/uploads/products/prod_mug.png"]'
WHERE id = 2;

UPDATE product SET
  params = '[{"key":"品牌","value":"LUMORA"},{"key":"蓝牙","value":"5.3"},{"key":"续航","value":"28小时(含充电仓)"},{"key":"防水","value":"IPX5"},{"key":"延迟","value":"低延迟游戏模式"},{"key":"产地","value":"中国"}]',
  specs = '[{"name":"颜色","options":[{"label":"墨黑","price":0},{"label":"珍珠白","price":0}]},{"name":"套餐","options":[{"label":"单只装","price":0},{"label":"双只装","price":10.00}]}]',
  detail_images = '["/uploads/products/prod_earbuds.png","/uploads/products/cat_electronics.png","/uploads/products/prod_watch.png"]'
WHERE id = 3;

UPDATE product SET
  params = '[{"key":"品牌","value":"LUMORA"},{"key":"屏幕","value":"1.8英寸 AMOLED"},{"key":"功能","value":"心率/血氧/睡眠监测"},{"key":"续航","value":"7天"},{"key":"产地","value":"中国"}]',
  specs = '[{"name":"表带","options":[{"label":"硅胶黑","price":0},{"label":"编织灰","price":0}]},{"name":"尺寸","options":[{"label":"41mm","price":0},{"label":"45mm","price":8.00}]}]',
  detail_images = '["/uploads/products/prod_watch.png","/uploads/products/cat_electronics.png","/uploads/products/prod_earbuds.png"]'
WHERE id = 4;

UPDATE product SET
  params = '[{"key":"品牌","value":"LUMORA"},{"key":"材质","value":"12oz 棉帆布"},{"key":"工艺","value":"加固提手"},{"key":"风格","value":"环保日常"},{"key":"产地","value":"中国"}]',
  specs = '[{"name":"颜色","options":[{"label":"原色","price":0},{"label":"炭灰","price":0}]},{"name":"尺寸","options":[{"label":"中号","price":0},{"label":"大号","price":3.00}]}]',
  detail_images = '["/uploads/products/prod_tote.png","/uploads/products/cat_fashion.png","/uploads/products/prod_roller.png"]'
WHERE id = 5;

UPDATE product SET
  params = '[{"key":"品牌","value":"LUMORA"},{"key":"材质","value":"304不锈钢"},{"key":"工艺","value":"双层真空"},{"key":"保温","value":"冷24h / 热12h"},{"key":"容量","value":"750ml"},{"key":"产地","value":"中国"}]',
  specs = '[{"name":"容量","options":[{"label":"500ml","price":0},{"label":"750ml","price":0},{"label":"1L","price":4.00}]},{"name":"颜色","options":[{"label":"钢本色","price":0},{"label":"雾霾蓝","price":0}]}]',
  detail_images = '["/uploads/products/prod_bottle.png","/uploads/products/cat_outdoor.png","/uploads/products/prod_mug.png"]'
WHERE id = 6;

UPDATE product SET
  params = '[{"key":"品牌","value":"LUMORA"},{"key":"材质","value":"天然玉石"},{"key":"配件","value":"刮痧板"},{"key":"功能","value":"淋巴按摩/护肤吸收"},{"key":"产地","value":"中国"}]',
  specs = '[{"name":"材质","options":[{"label":"天然玉石","price":0},{"label":"黑曜石","price":5.00}]}]',
  detail_images = '["/uploads/products/prod_roller.png","/uploads/products/cat_beauty.png","/uploads/products/prod_tote.png"]'
WHERE id = 7;

UPDATE product SET
  params = '[{"key":"品牌","value":"LUMORA"},{"key":"材质","value":"天然木"},{"key":"工艺","value":"手工制作"},{"key":"适用","value":"全年龄"},{"key":"产地","value":"中国"}]',
  specs = '[{"name":"难度","options":[{"label":"入门","price":0},{"label":"进阶","price":2.00}]},{"name":"件数","options":[{"label":"50片","price":0},{"label":"100片","price":3.00}]}]',
  detail_images = '["/uploads/products/prod_puzzle.png","/uploads/products/cat_toys.png","/uploads/products/prod_tote.png"]'
WHERE id = 8;
