# Frontend Techenical Spaces

<!-- markdownlint-disable MD024 MD012 -->

## Pages

### Dashboard `/dashboard`

#### Purpose

The purpose of this page is to provide a summery of learning and act as the default page when a user visit the web-app.

#### Components

This page contains the following components:

- Last Study session
  - shows last activity used
  - shows when the last activity used
  - summerizes wrong vs correct from last activity has a link to the group
- Study Progess - Total words study eg. 3/124 - across all study session show the total words studied out o all possible words in our database - display a mastery progress eg. 0%
- Quick States - success rate eg. 80% - total study sessions eg. 4 - totall active groups eg. 3 - study streakk eg. 4 days
- Stast Studying Button - goes to study activities page

We'll need following API Endpoints to power this page:

#### Needed API Endpoints

- GET /dashboard/last_study_session
- GET /dashboard/study-progress
- GET /dashboard/quick-stats

### Study Activities Index `/study_activities`

#### Purpose

The purpose of this page is show a collection of study activities with a thumbnail and its name, to either launch or view the study activity.

#### Components

- Study Activity Card
  - show a thumbnail of the study activity
  - the name of the study activity
  - a launch button to take us to the launch page
  - the view page to view more information about past study sessions for this study activity

#### Needed API Endpoints

- GET /api/study_activities

### Study Activity Show `/study-activities/:id`

#### Purpose

The purpose of this page is to show the details of a study activity and its past study sessions.

#### Components

- Name of study activity
- Thumbnail of study activity
- Description of the study activity
- Launch button
- Study activities paginated List
  - id
  - activity name
  - group name
  - start time
  - end time (inforred by the last word_review_ietm submitted)
  - number of review items

#### Needed API Endpoints

- GET /api/study_activities/:id
- GET /api/study_activities/:id/study_sessions

### Study Activity Launch `study-activities/:id/launch`

#### Purpose

The purpose of this page is to launch a study activity.

#### Components

- Name of study activity
- Launch form - to provide parameters for the study activity
  - select field for grop
  - launch now button

## Behaviour

After the formm is submitted a new tab opens with the study activity based on its URL provided in the database.

Also the after form is submitted the page will redirect to the study sessions show page

### Needed API Endpoints

- POST /api/study_activities

### Words Index `/words`

#### Purpose

The purpose of this page is to show all words in our database.

#### Components

- Paginated Word List
  - Columns
    - Japanese
    - Romaji
    - English
    - Correct Count
    - Wrong Count
  - Propagation with 100 items per page
  - Clicking the Japanese word will take us to the word show page  

#### Needed API Endpoints

- GET /api/words

### Word Show `/Words/:id`
  
#### Purpose

The purpose of this page is to show information about a specific word.

#### Components

- Japnese
- Romaji
- English
- Study Statistics
  - Correct Count
  - Wrong Count
- Word Groups
  - Show a series of pills eg. tags
  - When group name is clicked it will take us to the group show page

#### Needed API Endpoints

- GET /API/words/:id

### Word Groups Index `/groups`

#### Purpose

The purpose of this page is to show a list of groups of words in our database.

#### Components

- Paginated Word Group List
  - Columns
    - Group name
    - Word Count
  - Clicking the group name will take us to the group show page

#### Needed API Endpoints

- GET /api/groups

#### Group Show `/groups/:id`

##### Purpose

The purpose of this page is to show information about a specific group.

##### Components

- Group name
- Group Statistics
      - Total Word Count
- Words in Groups (Paginateds List of words)
      - Should use  the same coomponent as the words inedex page

#### Needed API Endpoints
- GET /api/groups/:id (the name and group starts)
- GET /api/groups/:id/words
- GET /api/groups/:id/study_sessions

#### Purpose
The purpose of this page is to show a list of study sessions in our database
#### Components
-Paginated Study Session List
  - Columns
    - Id
    - Activity name
    - Group name
    - Start time
    - End time
    - Number of Review Items
  - Clicking the study session id will take us to the study session show page
#### Needed API Endpoints
- GET /api/study_sessions

#### Study Session Show `/study_sessions/:id`

#### Purpose
The purpose of this page is to show information about a specific study session.  
#### Components
- Study Session details
    - Activity name
    - Group name
    - start time
    - end time
    - number of review items
- Words Review Items (Paginated list of words)
    - should use the same component as the words index page     
#### Needed API Endpoints
- GET /api/study-sessions/:id 
- GET /api/study-sessions/:id/words

#### Settings Page `/settings`

#### Purpose
The purpose of this page is to make configurations to the study portal.

#### Components
- Theme selection e.g. Light, Dark, System, default
- Reset History Button
  - This will delete all study sessions and word review items.
- Full Reset Button
  - this will drop all tables and re-create with seed data.

#### Needed API Endpoints
- POST /api/reset_history
- POST /api/full_reset