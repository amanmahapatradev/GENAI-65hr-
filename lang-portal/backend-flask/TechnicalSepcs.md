# Technical Specs

## Business Requirements

We are building a learning portal that acts as launchpad for study activities put also lets browse out vocabulary library.

- have an inventory of words in the target language
- have a group of words to thematic categories (e.g. animals, colors, foods, places, etc.)
- We want to store study session eg. words right and worong
  
### API Endpoints

### `GET/api/words`

- return a list of words 100 words at a time
- pagination

### Response Json

```json
{
    {
        "id": 1,
        "kanjji": "犬",
        "hiragana": "いぬ",
        "meaning": "dog",
        "category": "animal".
        "group_id": 1
    }
}
```
