package handler

// Note is a sample domain object for the notes example.
type Note struct {
	ID    string
	Title string
	Body  string
}

// Store is an in-memory notes store for demos.
type Store struct {
	items map[string]Note
}

func NewStore() *Store {
	return &Store{items: map[string]Note{}}
}

func (s *Store) Create(n Note) {
	if s.items == nil {
		s.items = map[string]Note{}
	}
	s.items[n.ID] = n
}

func (s *Store) Get(id string) (Note, bool) {
	n, ok := s.items[id]
	return n, ok
}

func (s *Store) List() []Note {
	out := make([]Note, 0, len(s.items))
	for _, n := range s.items {
		out = append(out, n)
	}
	return out
}
