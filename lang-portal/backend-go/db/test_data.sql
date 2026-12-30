-- Test fixture data for lang-portal/backend-go (test_words.db)
-- Matches db/migrations/0002_create_tables.sql and db/seeds/seed_config.json.
--
-- IMPORTANT: study_activities is intentionally left EMPTY (0 rows).
-- Because study_sessions and study_session_activities reference study_activities(id),
-- those tables and word_review_items are also left empty to preserve foreign keys.

PRAGMA foreign_keys = ON;

BEGIN TRANSACTION;

-- Clear any existing rows (leaves study_activities empty)
DELETE FROM word_review_items;
DELETE FROM study_session_activities;
DELETE FROM study_sessions;
DELETE FROM study_activities;
DELETE FROM words_groups;
DELETE FROM words;
DELETE FROM groups;

-- Groups (5)
INSERT INTO groups (id, name) VALUES (1, 'Core Verbs');
INSERT INTO groups (id, name) VALUES (2, 'Core Adjectives');
INSERT INTO groups (id, name) VALUES (3, 'Basic Greetings');
INSERT INTO groups (id, name) VALUES (4, 'Everyday Nouns');
INSERT INTO groups (id, name) VALUES (5, 'Numbers & Counting');

-- Words (62) & words_groups links (62)

-- Group 1: Core Verbs (data_verbs.json)
INSERT INTO words (id, japanese, romaji, english) VALUES (1, '払う', 'harau', 'to pay');
INSERT INTO words_groups (word_id, group_id) VALUES (1, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (2, '食べる', 'taberu', 'to eat');
INSERT INTO words_groups (word_id, group_id) VALUES (2, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (3, '飲む', 'nomu', 'to drink');
INSERT INTO words_groups (word_id, group_id) VALUES (3, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (4, '行く', 'iku', 'to go');
INSERT INTO words_groups (word_id, group_id) VALUES (4, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (5, '来る', 'kuru', 'to come');
INSERT INTO words_groups (word_id, group_id) VALUES (5, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (6, '見る', 'miru', 'to see / to watch');
INSERT INTO words_groups (word_id, group_id) VALUES (6, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (7, '聞く', 'kiku', 'to listen / to ask');
INSERT INTO words_groups (word_id, group_id) VALUES (7, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (8, '話す', 'hanasu', 'to speak');
INSERT INTO words_groups (word_id, group_id) VALUES (8, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (9, '書く', 'kaku', 'to write');
INSERT INTO words_groups (word_id, group_id) VALUES (9, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (10, '読む', 'yomu', 'to read');
INSERT INTO words_groups (word_id, group_id) VALUES (10, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (11, '買う', 'kau', 'to buy');
INSERT INTO words_groups (word_id, group_id) VALUES (11, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (12, '出す', 'dasu', 'to put out / to take out');
INSERT INTO words_groups (word_id, group_id) VALUES (12, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (13, 'いる', 'iru', 'to exist (living things)');
INSERT INTO words_groups (word_id, group_id) VALUES (13, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (14, 'ある', 'aru', 'to exist (non-living things)');
INSERT INTO words_groups (word_id, group_id) VALUES (14, 1);
INSERT INTO words (id, japanese, romaji, english) VALUES (15, 'する', 'suru', 'to do');
INSERT INTO words_groups (word_id, group_id) VALUES (15, 1);

-- Group 2: Core Adjectives (data_adjectives.json)
INSERT INTO words (id, japanese, romaji, english) VALUES (16, '大きい', 'ookii', 'big');
INSERT INTO words_groups (word_id, group_id) VALUES (16, 2);
INSERT INTO words (id, japanese, romaji, english) VALUES (17, '小さい', 'chiisai', 'small');
INSERT INTO words_groups (word_id, group_id) VALUES (17, 2);
INSERT INTO words (id, japanese, romaji, english) VALUES (18, '新しい', 'atarashii', 'new');
INSERT INTO words_groups (word_id, group_id) VALUES (18, 2);
INSERT INTO words (id, japanese, romaji, english) VALUES (19, '古い', 'furui', 'old');
INSERT INTO words_groups (word_id, group_id) VALUES (19, 2);
INSERT INTO words (id, japanese, romaji, english) VALUES (20, '美味しい', 'oishii', 'delicious');
INSERT INTO words_groups (word_id, group_id) VALUES (20, 2);
INSERT INTO words (id, japanese, romaji, english) VALUES (21, '高い', 'takai', 'high / expensive');
INSERT INTO words_groups (word_id, group_id) VALUES (21, 2);
INSERT INTO words (id, japanese, romaji, english) VALUES (22, '安い', 'yasui', 'cheap');
INSERT INTO words_groups (word_id, group_id) VALUES (22, 2);
INSERT INTO words (id, japanese, romaji, english) VALUES (23, '静か', 'shizuka', 'quiet');
INSERT INTO words_groups (word_id, group_id) VALUES (23, 2);
INSERT INTO words (id, japanese, romaji, english) VALUES (24, '元気', 'genki', 'energetic / healthy');
INSERT INTO words_groups (word_id, group_id) VALUES (24, 2);
INSERT INTO words (id, japanese, romaji, english) VALUES (25, '好き', 'suki', 'liked / favorite');
INSERT INTO words_groups (word_id, group_id) VALUES (25, 2);

-- Group 3: Basic Greetings (data_greetings.json)
INSERT INTO words (id, japanese, romaji, english) VALUES (26, 'こんにちは', 'konnichiwa', 'hello');
INSERT INTO words_groups (word_id, group_id) VALUES (26, 3);
INSERT INTO words (id, japanese, romaji, english) VALUES (27, 'ありがとう', 'arigatou', 'thank you');
INSERT INTO words_groups (word_id, group_id) VALUES (27, 3);
INSERT INTO words (id, japanese, romaji, english) VALUES (28, 'おはよう', 'ohayou', 'good morning');
INSERT INTO words_groups (word_id, group_id) VALUES (28, 3);
INSERT INTO words (id, japanese, romaji, english) VALUES (29, 'こんばんは', 'konbanwa', 'good evening');
INSERT INTO words_groups (word_id, group_id) VALUES (29, 3);
INSERT INTO words (id, japanese, romaji, english) VALUES (30, 'すみません', 'sumimasen', 'excuse me / sorry');
INSERT INTO words_groups (word_id, group_id) VALUES (30, 3);
INSERT INTO words (id, japanese, romaji, english) VALUES (31, 'はい', 'hai', 'yes');
INSERT INTO words_groups (word_id, group_id) VALUES (31, 3);
INSERT INTO words (id, japanese, romaji, english) VALUES (32, 'いいえ', 'iie', 'no');
INSERT INTO words_groups (word_id, group_id) VALUES (32, 3);
INSERT INTO words (id, japanese, romaji, english) VALUES (33, 'さようなら', 'sayounara', 'goodbye');
INSERT INTO words_groups (word_id, group_id) VALUES (33, 3);
INSERT INTO words (id, japanese, romaji, english) VALUES (34, 'お願いします', 'onegaishimasu', 'please');
INSERT INTO words_groups (word_id, group_id) VALUES (34, 3);
INSERT INTO words (id, japanese, romaji, english) VALUES (35, 'ごめんなさい', 'gomennasai', 'I am sorry');
INSERT INTO words_groups (word_id, group_id) VALUES (35, 3);

-- Group 4: Everyday Nouns (data_nouns.json)
INSERT INTO words (id, japanese, romaji, english) VALUES (36, '水', 'mizu', 'water');
INSERT INTO words_groups (word_id, group_id) VALUES (36, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (37, '本', 'hon', 'book');
INSERT INTO words_groups (word_id, group_id) VALUES (37, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (38, '車', 'kuruma', 'car');
INSERT INTO words_groups (word_id, group_id) VALUES (38, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (39, '家', 'ie', 'house / home');
INSERT INTO words_groups (word_id, group_id) VALUES (39, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (40, '学校', 'gakkou', 'school');
INSERT INTO words_groups (word_id, group_id) VALUES (40, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (41, '駅', 'eki', 'train station');
INSERT INTO words_groups (word_id, group_id) VALUES (41, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (42, '電車', 'densha', 'train');
INSERT INTO words_groups (word_id, group_id) VALUES (42, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (43, '友達', 'tomodachi', 'friend');
INSERT INTO words_groups (word_id, group_id) VALUES (43, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (44, '時間', 'jikan', 'time');
INSERT INTO words_groups (word_id, group_id) VALUES (44, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (45, '今日', 'kyou', 'today');
INSERT INTO words_groups (word_id, group_id) VALUES (45, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (46, '明日', 'ashita', 'tomorrow');
INSERT INTO words_groups (word_id, group_id) VALUES (46, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (47, '昨日', 'kinou', 'yesterday');
INSERT INTO words_groups (word_id, group_id) VALUES (47, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (48, 'お金', 'okane', 'money');
INSERT INTO words_groups (word_id, group_id) VALUES (48, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (49, '仕事', 'shigoto', 'work / job');
INSERT INTO words_groups (word_id, group_id) VALUES (49, 4);
INSERT INTO words (id, japanese, romaji, english) VALUES (50, 'ご飯', 'gohan', 'rice / meal');
INSERT INTO words_groups (word_id, group_id) VALUES (50, 4);

-- Group 5: Numbers & Counting (data_numbers.json)
INSERT INTO words (id, japanese, romaji, english) VALUES (51, '一', 'ichi', 'one');
INSERT INTO words_groups (word_id, group_id) VALUES (51, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (52, '二', 'ni', 'two');
INSERT INTO words_groups (word_id, group_id) VALUES (52, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (53, '三', 'san', 'three');
INSERT INTO words_groups (word_id, group_id) VALUES (53, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (54, '四', 'yon', 'four');
INSERT INTO words_groups (word_id, group_id) VALUES (54, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (55, '五', 'go', 'five');
INSERT INTO words_groups (word_id, group_id) VALUES (55, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (56, '六', 'roku', 'six');
INSERT INTO words_groups (word_id, group_id) VALUES (56, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (57, '七', 'nana', 'seven');
INSERT INTO words_groups (word_id, group_id) VALUES (57, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (58, '八', 'hachi', 'eight');
INSERT INTO words_groups (word_id, group_id) VALUES (58, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (59, '九', 'kyuu', 'nine');
INSERT INTO words_groups (word_id, group_id) VALUES (59, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (60, '十', 'juu', 'ten');
INSERT INTO words_groups (word_id, group_id) VALUES (60, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (61, '百', 'hyaku', 'hundred');
INSERT INTO words_groups (word_id, group_id) VALUES (61, 5);
INSERT INTO words (id, japanese, romaji, english) VALUES (62, '千', 'sen', 'thousand');
INSERT INTO words_groups (word_id, group_id) VALUES (62, 5);

COMMIT;
