package httpapi

import (
	"net/http"
	"strings"
)

// handleWorkoutGuide lists global workout and gym machine guides with safety
// guards. Every signed-in user (member, owner, admin) can read it.
func (s *Server) handleWorkoutGuide(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	group := strings.TrimSpace(r.URL.Query().Get("group"))
	equipment := strings.TrimSpace(r.URL.Query().Get("equipment"))
	where := []string{"is_global = true", "COALESCE(deleted_at, NULL) IS NULL"}
	args := []any{}
	if q != "" {
		args = append(args, "%"+q+"%")
		where = append(where, "(name ILIKE $1 OR COALESCE(muscle_group,'') ILIKE $1 OR COALESCE(equipment,'') ILIKE $1)")
	}
	if group != "" && !strings.EqualFold(group, "all") {
		args = append(args, group)
		where = append(where, "lower(COALESCE(guide_category,'')) = lower($"+itoa(len(args))+")")
	}
	if equipment != "" && !strings.EqualFold(equipment, "all") {
		args = append(args, equipment)
		where = append(where, "lower(COALESCE(equipment,'')) = lower($"+itoa(len(args))+")")
	}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT id::text, name, COALESCE(muscle_group,''), COALESCE(equipment,''), difficulty,
		COALESCE(instructions,''), COALESCE(safety_notes,''), COALESCE(guide_category,''), COALESCE(video_url,'')
		FROM fitness.exercises WHERE `+strings.Join(where, " AND ")+`
		ORDER BY CASE difficulty WHEN 'beginner' THEN 0 WHEN 'intermediate' THEN 1 ELSE 2 END, name LIMIT 200`, args...)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var id, name, muscle, equip, diff, instructions, safety, category, video string
		if err := rows.Scan(&id, &name, &muscle, &equip, &diff, &instructions, &safety, &category, &video); err != nil {
			writeErr(w, err)
			return
		}
		list = append(list, map[string]any{"id": id, "name": name, "muscle_group": muscle, "equipment": equip, "difficulty": diff,
			"instructions": instructions, "safety_notes": safety, "category": category, "video_url": video})
	}
	writeJSON(w, 200, map[string]any{"items": list})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
