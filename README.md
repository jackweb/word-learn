# What is word-learn

`word-learn` is a Go program that integrates Telegram API with Claude.
The aim is to let me learn new words in different foreign languages every day.
It connects to a MySQL database where word list and language list are stored.
Using Telegram API, it manages Telegram Bot so it reacts on several commands.
It is possible to add a new word, it is possible to set a new list of languages.

Periodically, it requests Claude, prepares translations of a word to given languages, provides example sentences etc.
Everything is driven by prompt that asks for using a special template.
