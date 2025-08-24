-- Create the apps table
CREATE TABLE IF NOT EXISTS apps (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  idea TEXT,
  repo TEXT,
  status TEXT CHECK (status IN ('idea', 'in_progress', 'completed', 'archived')) DEFAULT 'idea',
  completion_percent INT CHECK (completion_percent BETWEEN 0 AND 100) DEFAULT 0,
  tags TEXT[],
  notes TEXT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

-- Create an index on status for faster filtering
CREATE INDEX IF NOT EXISTS idx_apps_status ON apps(status);

-- Create an index on tags for faster tag-based searches
CREATE INDEX IF NOT EXISTS idx_apps_tags ON apps USING GIN(tags);

-- Insert seed data
INSERT INTO apps (name, idea, repo, status, completion_percent, tags, notes) VALUES
  ('TaskFlow Pro', 'A productivity app with Kanban boards and time tracking', 'https://github.com/username/taskflow-pro', 'in_progress', 75, ARRAY['productivity', 'kanban', 'time-tracking'], 'Need to implement notifications and mobile responsive design'),
  ('Expense Tracker', 'Simple expense tracking with categories and budgets', 'https://github.com/username/expense-tracker', 'completed', 100, ARRAY['finance', 'budgeting', 'mobile'], 'App is complete and deployed to app stores'),
  ('Code Snippet Manager', 'Organize and share code snippets with syntax highlighting', '', 'idea', 0, ARRAY['developer-tools', 'code', 'productivity'], 'Research existing solutions and competitor analysis needed'),
  ('Recipe Finder', 'AI-powered recipe suggestions based on available ingredients', 'https://github.com/username/recipe-finder', 'archived', 45, ARRAY['food', 'ai', 'mobile'], 'Project put on hold due to API costs, might revisit later'),
  ('Fitness Tracker', 'Personal workout and nutrition tracking application', 'https://github.com/username/fitness-tracker', 'in_progress', 30, ARRAY['health', 'fitness', 'tracking'], 'Currently working on workout logging features');
