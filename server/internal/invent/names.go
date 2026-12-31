package invent

// A word is a part of a name in two languages.
type word struct{ uk, en string }

var givenNames = map[Sex][]word{
	Male: {
		{"Андрій", "Andrii"}, {"Богдан", "Bohdan"}, {"Василь", "Vasyl"}, {"Данило", "Danylo"}, {"Іван", "Ivan"},
		{"Лук'ян", "Lukian"}, {"Микола", "Mykola"}, {"Остап", "Ostap"}, {"Петро", "Petro"}, {"Тарас", "Taras"},
	},
	Female: {
		{"Ганна", "Hanna"}, {"Дарина", "Daryna"}, {"Зоряна", "Zoriana"}, {"Катерина", "Kateryna"}, {"Леся", "Lesia"},
		{"Марія", "Mariia"}, {"Оксана", "Oksana"}, {"Олена", "Olena"}, {"Софія", "Sofiia"}, {"Явдоха", "Yavdokha"},
	},
}

// The surnames are made from everyday words. They have the same form for both sexes.
var surnames = []word{
	{"Борщенко", "Borshchenko"}, {"Вареничук", "Varenychuk"}, {"Глечикенко", "Hlechykenko"}, {"Дощенко", "Doshchenko"},
	{"Жолуденко", "Zholudenko"}, {"Їжаченко", "Yizhachenko"}, {"Кошиченко", "Koshychenko"}, {"Лопушенко", "Lopushenko"},
	{"Млинчук", "Mlynchuk"}, {"Огірчук", "Ohirchuk"}, {"Пиріжчук", "Pyrizhchuk"}, {"Равличук", "Ravlychuk"},
	{"Сніжчук", "Snizhchuk"}, {"Туманчук", "Tumanchuk"}, {"Хмарченко", "Khmarchenko"}, {"Чайниченко", "Chainychenko"},
}
