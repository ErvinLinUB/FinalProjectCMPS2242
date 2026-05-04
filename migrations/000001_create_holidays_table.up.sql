CREATE TABLE IF NOT EXISTS holidays (
    id         bigserial PRIMARY KEY,
    year       int NOT NULL,
    month      int NOT NULL,
    day        text NOT NULL,
    date       text NOT NULL,
    occasion   text NOT NULL
);

INSERT INTO holidays (year, month, day, date, occasion) VALUES
    (2026, 1,  'Thursday',  '1st January',    'New Year''s Day'),
    (2026, 1,  'Thursday',  '15th January',   'George Price Day'),
    (2026, 3,  'Monday',    '9th March',      'National Heroes and Benefactor Day'),
    (2026, 4,  'Friday',    '3rd April',      'Good Friday'),
    (2026, 4,  'Saturday',  '4th April',      'Holy Saturday'),
    (2026, 4,  'Monday',    '6th April',      'Easter Monday'),
    (2026, 5,  'Friday',    '1st May',        'Labour Day'),
    (2026, 8,  'Saturday',  '1st August',     'Emancipation Day'),
    (2026, 9,  'Thursday',  '10th September', 'St. George''s Caye Day'),
    (2026, 9,  'Monday',    '21st September', 'Independence Day'),
    (2026, 10, 'Monday',    '12th October',   'Indigenous People''s Resistance Day'),
    (2026, 11, 'Thursday',  '19th November',  'Garifuna Settlement Day'),
    (2026, 12, 'Friday',    '25th December',  'Christmas Day'),
    (2026, 12, 'Saturday',  '26th December',  'Boxing Day');