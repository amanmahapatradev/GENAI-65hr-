require 'net/http'
require 'json'

module APIHelpers
  BASE_URL = ENV.fetch('API_URL', 'http://127.0.0.1:8080')

  def api_request(method, path, body = nil)
    uri = URI("#{BASE_URL}#{path}")
    req = Net::HTTP.const_get(method.to_s.capitalize).new(uri)
    if !body.nil?
      req['Content-Type'] = 'application/json'
      req.body = JSON.generate(body)
    end
    Net::HTTP.start(uri.host, uri.port) { |http| http.request(req) }
  end

  def expect_json_status(res, status)
    expect(res.code.to_i).to eq(status), "Expected HTTP #{status}, got #{res.code}: #{res.body}"
    expect(res['content-type']).to include('application/json')
    JSON.parse(res.body)
  end

  def expect_pagination(data, expected_per_page: 100)
    expect(data).to include('items', 'pagination')
    expect(data['items']).to be_an(Array)
    expect(data['pagination']).to include(
      'current_page' => be_a(Integer),
      'total_pages' => be_a(Integer),
      'total_items' => be_a(Integer),
      'items_per_page' => expected_per_page
    )
  end
end

RSpec.configure do |config|
  config.include APIHelpers
  config.expect_with :rspec do |expectations|
    expectations.include_chain_clauses_in_custom_matcher_descriptions = true
  end
  config.disable_monkey_patching!
end
