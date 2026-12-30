# frozen_string_literal: true

require_relative 'spec_helper'

RSpec.describe 'Lang Portal API' do
  before(:all) do
    res = api_request(:post, '/api/full_reset')
    raise "Failed to reset database before specs: #{res.code} #{res.body}" unless res.code.to_i == 200
  end

  after(:all) do
    api_request(:post, '/api/full_reset')
  end

  describe 'Error handling contracts' do
    it 'returns 404 JSON for an unknown route' do
      data = expect_json_status(api_request(:get, '/api/does_not_exist'), 404)
      expect(data).to include('error')
    end

    it 'returns 405 JSON for a disallowed HTTP method' do
      data = expect_json_status(api_request(:delete, '/api/words'), 405)
      expect(data).to include('error')
    end

    it 'returns 400 JSON for an invalid path ID' do
      data = expect_json_status(api_request(:get, '/api/words/abc'), 400)
      expect(data).to include('error')
    end

    it 'returns 404 JSON for a missing word' do
      data = expect_json_status(api_request(:get, '/api/words/9999'), 404)
      expect(data).to include('error')
    end
  end

  describe 'Dashboard (empty history)' do
    it 'returns 404 for GET /api/dashboard/last_study_session' do
      data = expect_json_status(api_request(:get, '/api/dashboard/last_study_session'), 404)
      expect(data).to include('error')
    end

    it 'returns 404 for frontend alias GET /dashboard/last_study_session' do
      data = expect_json_status(api_request(:get, '/dashboard/last_study_session'), 404)
      expect(data).to include('error')
    end

    it 'returns progress for GET /api/dashboard/study_progress' do
      data = expect_json_status(api_request(:get, '/api/dashboard/study_progress'), 200)
      expect(data).to eq('total_words_studied' => 0, 'total_available_words' => 62)
    end

    it 'returns progress for frontend alias GET /dashboard/study-progress' do
      data = expect_json_status(api_request(:get, '/dashboard/study-progress'), 200)
      expect(data).to eq('total_words_studied' => 0, 'total_available_words' => 62)
    end

    it 'returns quick stats for GET /api/dashboard/quick_stats' do
      data = expect_json_status(api_request(:get, '/api/dashboard/quick_stats'), 200)
      expect(data).to include(
        'success_rate' => 0,
        'total_study_sessions' => 0,
        'total_active_groups' => 0,
        'study_streak_days' => 0
      )
    end

    it 'returns quick stats for frontend alias GET /dashboard/quick-stats' do
      data = expect_json_status(api_request(:get, '/dashboard/quick-stats'), 200)
      expect(data).to include('success_rate', 'total_study_sessions', 'total_active_groups', 'study_streak_days')
    end
  end

  describe 'Study Activities (read & CRUD)' do
    it 'lists all study activities via GET /api/study_activities' do
      data = expect_json_status(api_request(:get, '/api/study_activities'), 200)
      expect(data).to be_an(Array)
      expect(data.size).to eq(4)
      expect(data.first).to include('id', 'name', 'thumbnail_url', 'description', 'url')
    end

    it 'returns a single activity via GET /api/study_activities/:id' do
      data = expect_json_status(api_request(:get, '/api/study_activities/1'), 200)
      expect(data).to include('id' => 1, 'name' => 'Typing Tutor')
    end

    it 'returns 404 for nonexistent GET /api/study_activities/9999' do
      expect_json_status(api_request(:get, '/api/study_activities/9999'), 404)
    end

    it 'lists sessions via GET /api/study_activities/:id/study_sessions' do
      empty_data = expect_json_status(api_request(:get, '/api/study_activities/1/study_sessions?page=1'), 200)
      expect_pagination(empty_data)

      expect_json_status(api_request(:post, '/api/study_activities', { group_id: 1, study_activity_id: 1 }), 201)
      data = expect_json_status(api_request(:get, '/api/study_activities/1/study_sessions?page=1'), 200)
      expect_pagination(data)
      expect(data['pagination']['total_items']).to eq(1)
      expect(data['items'].first).to include(
        'id' => be_a(Integer),
        'activity_name' => 'Typing Tutor',
        'group_name' => 'Core Verbs',
        'start_time' => be_a(String),
        'end_time' => be_a(String),
        'review_items_count' => be_a(Integer)
      )
    ensure
      api_request(:post, '/api/reset_history')
    end

    it 'updates and deletes an activity, enforcing unique names' do
      updated = expect_json_status(api_request(:put, '/api/study_activities/4', {
        name: 'Kanji Writing',
        thumbnail_url: 'https://example.com/kw.png',
        description: 'Updated description',
        url: 'http://localhost:5173/apps/kanji-writing'
      }), 200)
      expect(updated['name']).to eq('Kanji Writing')

      conflict = expect_json_status(api_request(:put, '/api/study_activities/4', { name: 'Typing Tutor' }), 409)
      expect(conflict).to include('error')

      deleted = expect_json_status(api_request(:delete, '/api/study_activities/4'), 200)
      expect(deleted['success']).to eq(true)

      expect_json_status(api_request(:get, '/api/study_activities/4'), 404)
    ensure
      api_request(:post, '/api/full_reset')
    end
  end

  describe 'Words (read & CRUD)' do
    it 'lists paginated words via GET /api/words' do
      data = expect_json_status(api_request(:get, '/api/words?page=1'), 200)
      expect_pagination(data)
      expect(data['pagination']['total_items']).to eq(62)
      expect(data['items'].size).to eq(62)
      expect(data['items'].first).to include(
        'id' => be_a(Integer),
        'japanese' => be_a(String),
        'romaji' => be_a(String),
        'english' => be_a(String),
        'correct_count' => be_a(Integer),
        'wrong_count' => be_a(Integer)
      )
    end

    it 'returns a single word without parts via GET /api/words/:id' do
      data = expect_json_status(api_request(:get, '/api/words/1'), 200)
      expect(data).to include(
        'id' => 1,
        'japanese' => '払う',
        'romaji' => 'harau',
        'english' => 'to pay',
        'stats' => a_hash_including('correct_count' => be_a(Integer), 'wrong_count' => be_a(Integer)),
        'groups' => be_an(Array)
      )
      expect(data['groups']).not_to be_empty
      expect(data['groups'].first).to include('id' => be_a(Integer), 'name' => be_a(String))
      expect(data).not_to have_key('parts')
    end

    it 'creates, updates, and deletes a word' do
      created = expect_json_status(api_request(:post, '/api/words', {
        japanese: '空',
        romaji: 'sora',
        english: 'sky',
        group_ids: [1]
      }), 201)
      word_id = created['id']
      expect(created['groups'].map { |g| g['id'] }).to eq([1])

      updated = expect_json_status(api_request(:put, "/api/words/#{word_id}", {
        japanese: '空',
        romaji: 'sora',
        english: 'sky / heaven'
      }), 200)
      expect(updated['english']).to eq('sky / heaven')

      deleted = expect_json_status(api_request(:delete, "/api/words/#{word_id}"), 200)
      expect(deleted['success']).to eq(true)

      expect_json_status(api_request(:get, "/api/words/#{word_id}"), 404)
    end
  end

  describe 'Groups (read & CRUD)' do
    it 'lists paginated groups via GET /api/groups' do
      data = expect_json_status(api_request(:get, '/api/groups?page=1'), 200)
      expect_pagination(data)
      expect(data['pagination']['total_items']).to eq(5)
      expect(data['items'].size).to eq(5)
      expect(data['items'].first).to include(
        'id' => be_a(Integer),
        'name' => be_a(String),
        'word_count' => be_a(Integer)
      )
    end

    it 'returns a single group via GET /api/groups/:id' do
      data = expect_json_status(api_request(:get, '/api/groups/1'), 200)
      expect(data).to include('id' => 1, 'name' => 'Core Verbs', 'stats' => { 'total_word_count' => 15 })
    end

    it 'returns 404 for nonexistent GET /api/groups/9999' do
      data = expect_json_status(api_request(:get, '/api/groups/9999'), 404)
      expect(data).to include('error')
    end

    it 'lists words in a group via GET /api/groups/:id/words' do
      data = expect_json_status(api_request(:get, '/api/groups/1/words?page=1'), 200)
      expect_pagination(data)
      expect(data['pagination']['total_items']).to eq(15)
      expect(data['items'].size).to eq(15)
      expect(data['items'].first).to include(
        'id' => be_a(Integer),
        'japanese' => be_a(String),
        'romaji' => be_a(String),
        'english' => be_a(String),
        'correct_count' => be_a(Integer),
        'wrong_count' => be_a(Integer)
      )
    end

    it 'lists study sessions in a group via GET /api/groups/:id/study_sessions' do
      empty_data = expect_json_status(api_request(:get, '/api/groups/1/study_sessions?page=1'), 200)
      expect_pagination(empty_data)

      expect_json_status(api_request(:post, '/api/study_sessions', { group_id: 1, study_activity_id: 1 }), 201)
      data = expect_json_status(api_request(:get, '/api/groups/1/study_sessions?page=1'), 200)
      expect_pagination(data)
      expect(data['pagination']['total_items']).to eq(1)
      expect(data['items'].first).to include(
        'id' => be_a(Integer),
        'activity_name' => 'Typing Tutor',
        'group_name' => 'Core Verbs',
        'start_time' => be_a(String),
        'end_time' => be_a(String),
        'review_items_count' => be_a(Integer)
      )
    ensure
      api_request(:post, '/api/reset_history')
    end

    it 'returns 409 JSON for a duplicate group' do
      data = expect_json_status(api_request(:post, '/api/groups', { name: 'Core Verbs' }), 409)
      expect(data).to include('error')
    end

    it 'creates, updates, and deletes a group' do
      created = expect_json_status(api_request(:post, '/api/groups', { name: 'Travel Phrases' }), 201)
      group_id = created['id']

      expect_json_status(api_request(:put, "/api/groups/#{group_id}", { name: 'Core Verbs' }), 409)

      updated = expect_json_status(api_request(:put, "/api/groups/#{group_id}", { name: 'Travel & Transit' }), 200)
      expect(updated['name']).to eq('Travel & Transit')

      deleted = expect_json_status(api_request(:delete, "/api/groups/#{group_id}"), 200)
      expect(deleted['success']).to eq(true)

      expect_json_status(api_request(:get, "/api/groups/#{group_id}"), 404)
    end
  end

  describe 'Study Sessions, Reviews, Dashboard Updates & Resets' do
    it 'runs the full session lifecycle and reset endpoints' do
      # Launch study activity via POST /api/study_activities
      launched = expect_json_status(api_request(:post, '/api/study_activities', { group_id: 1, study_activity_id: 1 }), 201)
      expect(launched).to include('id' => be_a(Integer), 'group_id' => 1, 'study_activity_id' => 1, 'created_at' => be_a(String))

      # Reject invalid session creation
      expect_json_status(api_request(:post, '/api/study_sessions', { group_id: -1, study_activity_id: 1 }), 400)

      # Create session via POST /api/study_sessions
      session = expect_json_status(api_request(:post, '/api/study_sessions', { group_id: 2, study_activity_id: 2 }), 201)
      sid = session['id']

      # Session activity validation + creation
      expect_json_status(api_request(:post, "/api/study_sessions/#{sid}/activities", { group_id: 2 }), 400)
      expect_json_status(api_request(:post, "/api/study_sessions/#{sid}/activities", { group_id: 2, study_activity_id: 9999 }), 404)
      sa = expect_json_status(api_request(:post, "/api/study_sessions/#{sid}/activities", { group_id: 2, study_activity_id: 2 }), 201)
      expect(sa).to include('id' => be_a(Integer), 'study_session_id' => sid, 'group_id' => 2, 'created_at' => be_a(String))

      # Reviews (direct + activity route + validation)
      expect_json_status(api_request(:post, "/api/study_sessions/#{sid}/words/1/review", {}), 400)
      r1 = expect_json_status(api_request(:post, "/api/study_sessions/#{sid}/words/1/review", { correct: true }), 201)
      expect(r1).to include('success' => true, 'word_id' => 1, 'study_session_id' => sid, 'correct' => true, 'created_at' => be_a(String))

      expect_json_status(api_request(:post, "/api/study_sessions/#{sid}/activities/9999/reviews", { word_id: 2, correct: false }), 404)
      r2 = expect_json_status(api_request(:post, "/api/study_sessions/#{sid}/activities/#{sa['id']}/reviews", { word_id: 2, correct: false }), 201)
      expect(r2).to include('success' => true, 'word_id' => 2, 'study_session_id' => sid, 'correct' => false, 'created_at' => be_a(String))

      # Read sessions (canonical + frontend aliases)
      list = expect_json_status(api_request(:get, '/api/study_sessions?page=1'), 200)
      expect_pagination(list)
      expect(list['pagination']['total_items']).to eq(2)

      detail = expect_json_status(api_request(:get, "/api/study_sessions/#{sid}"), 200)
      expect(detail).to include('id' => sid, 'activity_name' => 'Flashcards', 'group_name' => 'Core Adjectives', 'review_items_count' => 2)

      alias_detail = expect_json_status(api_request(:get, "/api/study-sessions/#{sid}"), 200)
      expect(alias_detail['id']).to eq(sid)

      words = expect_json_status(api_request(:get, "/api/study_sessions/#{sid}/words?page=1"), 200)
      expect_pagination(words)
      expect(words['pagination']['total_items']).to eq(2)

      alias_words = expect_json_status(api_request(:get, "/api/study-sessions/#{sid}/words?page=1"), 200)
      expect_pagination(alias_words)
      expect(alias_words['pagination']['total_items']).to eq(2)

      # Dashboard reflects session & reviews
      last = expect_json_status(api_request(:get, '/api/dashboard/last_study_session'), 200)
      expect(last).to include('id' => sid, 'correct_count' => 1, 'wrong_count' => 1)

      alias_last = expect_json_status(api_request(:get, '/dashboard/last_study_session'), 200)
      expect(alias_last['id']).to eq(sid)

      progress = expect_json_status(api_request(:get, '/api/dashboard/study_progress'), 200)
      expect(progress).to eq('total_words_studied' => 2, 'total_available_words' => 62)

      stats = expect_json_status(api_request(:get, '/api/dashboard/quick_stats'), 200)
      expect(stats).to include('success_rate' => 50, 'total_study_sessions' => 2, 'total_active_groups' => 2, 'study_streak_days' => 1)

      # Reset history clears sessions, keeps words
      rh = expect_json_status(api_request(:post, '/api/reset_history'), 200)
      expect(rh).to include('success' => true, 'message' => 'Study history has been reset')
      expect_json_status(api_request(:get, '/api/dashboard/last_study_session'), 404)
      expect(expect_json_status(api_request(:get, '/api/words'), 200)['pagination']['total_items']).to eq(62)

      # Full reset restores complete seeded state
      fr = expect_json_status(api_request(:post, '/api/full_reset'), 200)
      expect(fr).to include('success' => true, 'message' => 'System has been fully reset')
      expect(expect_json_status(api_request(:get, '/api/words'), 200)['pagination']['total_items']).to eq(62)
      expect(expect_json_status(api_request(:get, '/api/groups'), 200)['pagination']['total_items']).to eq(5)
      expect(expect_json_status(api_request(:get, '/api/study_activities'), 200).size).to eq(4)
    end
  end
end
