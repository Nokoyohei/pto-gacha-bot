import { useEffect, useState } from 'react'

interface DrawResult {
  id: number
  date: string
  result: string
  username: string
}

function App() {
  const [results, setResults] = useState<DrawResult[]>([])
  const [loading, setLoading] = useState(true)
  const [filter, setFilter] = useState('')

  useEffect(() => {
    fetch('/api/results')
      .then(res => res.json())
      .then(data => {
        setResults(data || [])
        setLoading(false)
      })
      .catch(() => setLoading(false))
  }, [])

  const filteredResults = filter
    ? results.filter(r => r.username === filter)
    : results

  const usernames = [...new Set(results.map(r => r.username))]

  const stats = usernames.map(username => {
    const userResults = results.filter(r => r.username === username)
    return {
      username,
      count: userResults.length,
    }
  })

  return (
    <div className="min-h-screen bg-gray-900 text-white p-8">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-3xl font-bold mb-8 text-center">
          PandaTO Gacha Results
        </h1>

        {/* Stats */}
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
          {stats.map(s => (
            <div
              key={s.username}
              className="bg-gray-800 rounded-lg p-4 text-center cursor-pointer hover:bg-gray-700 transition"
              onClick={() => setFilter(filter === s.username ? '' : s.username)}
            >
              <div className="text-sm text-gray-400">{s.username}</div>
              <div className="text-2xl font-bold text-yellow-400">{s.count}</div>
              <div className="text-xs text-gray-500">draws</div>
            </div>
          ))}
        </div>

        {/* Filter indicator */}
        {filter && (
          <div className="mb-4 flex items-center gap-2">
            <span className="text-gray-400">Filtering:</span>
            <span className="bg-yellow-500 text-black px-2 py-1 rounded text-sm font-medium">
              {filter}
            </span>
            <button
              onClick={() => setFilter('')}
              className="text-gray-400 hover:text-white"
            >
              Clear
            </button>
          </div>
        )}

        {/* Results table */}
        <div className="bg-gray-800 rounded-lg overflow-hidden">
          <table className="w-full">
            <thead className="bg-gray-700">
              <tr>
                <th className="px-4 py-3 text-left text-sm font-medium text-gray-300">Date</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-gray-300">User</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-gray-300">Result</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-700">
              {loading ? (
                <tr>
                  <td colSpan={3} className="px-4 py-8 text-center text-gray-400">
                    Loading...
                  </td>
                </tr>
              ) : filteredResults.length === 0 ? (
                <tr>
                  <td colSpan={3} className="px-4 py-8 text-center text-gray-400">
                    No results yet
                  </td>
                </tr>
              ) : (
                filteredResults.map(r => (
                  <tr key={r.id} className="hover:bg-gray-750">
                    <td className="px-4 py-3 text-sm text-gray-300">{r.date}</td>
                    <td className="px-4 py-3 text-sm">
                      <span className="bg-gray-600 px-2 py-1 rounded text-xs">
                        {r.username}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-sm text-yellow-300 font-medium">
                      {r.result}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        <div className="mt-4 text-center text-gray-500 text-sm">
          Total: {filteredResults.length} results
        </div>
      </div>
    </div>
  )
}

export default App
