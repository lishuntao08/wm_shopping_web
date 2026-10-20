-- 补充商品详情纯文本（detail_text）。仅 UPDATE，不 DROP，保 cart/orders 表。
UPDATE product SET detail_text =
'LUMORA 手工陶瓷杯，采用高温釉下彩工艺，每一只都带着匠人的温度。
杯壁厚实保温，握感圆润不烫手，适合咖啡、茶与每日清晨的第一杯水。
随附礼盒包装，自用体面，赠礼有心意。'
WHERE id = 1;

UPDATE product SET detail_text =
'北欧风桌面收纳托盘，天然榉木打磨，边角圆润不伤手。
一格多用：钥匙、首饰、文具、香薰随你摆放，让桌面回归清爽。
木纹清晰，每块都独具纹理，是工位上的一抹温柔。'
WHERE id = 2;

UPDATE product SET detail_text =
'便携保温水壶，316 食品级内胆，12 小时长效锁温。
一键弹盖单手可开，运动、通勤、露营都能轻松带在身边。
哑光涂层防指纹，500ml 轻巧不占地。'
WHERE id = 3;

UPDATE product SET detail_text =
'极简棉麻抱枕套，亲肤透气，四季皆宜。
隐形拉链拆洗方便，内芯可自由搭配，给沙发添一份松弛感。
低饱和色调，轻松融入各种家居风格。'
WHERE id = 4;

UPDATE product SET detail_text =
'香薰蜡烛，大豆蜡手工浇注，燃烧干净无黑烟。
前调柑橘、中调白茶、尾调雪松，约 40 小时舒缓陪伴。
陶杯可循环作收纳，环保又耐看。'
WHERE id = 5;

UPDATE product SET detail_text =
'无线蓝牙耳机，13mm 动圈单元，低频饱满人声清晰。
入耳轻巧佩戴稳固，单次续航 8 小时，配合充电仓共 32 小时。
触控操作，IPX4 防汗，运动通勤都合适。'
WHERE id = 6;

UPDATE product SET detail_text =
'黄铜书签，激光雕刻细腻纹样，岁月里会养出温润包浆。
夹在书页间，是阅读的仪式感，也是案头的低调装饰。
礼盒装，送给爱书的人正合适。'
WHERE id = 7;

UPDATE product SET detail_text =
'手冲咖啡分享壶，高硼硅玻璃耐冷耐热，刻度清晰易控水。
壶嘴细长出水流畅，轻松驾驭日常手冲与冷萃。
配套滤杯可叠放，收纳不占空间。'
WHERE id = 8;
