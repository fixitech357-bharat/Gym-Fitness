-- JourneyFitDaily - complete relational schema
-- Schemas: platform (shared SaaS foundation) + fitness (fitness product domain)

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE SCHEMA IF NOT EXISTS platform;
CREATE SCHEMA IF NOT EXISTS fitness;

-- ============================================================
-- PLATFORM SCHEMA
-- ============================================================

CREATE TABLE platform.products (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code text NOT NULL UNIQUE,
  name text NOT NULL,
  description text,
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE platform.plans (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  product_id uuid NOT NULL REFERENCES platform.products(id),
  code text NOT NULL UNIQUE,
  name text NOT NULL,
  audience text NOT NULL CHECK (audience IN ('gym','individual')),
  description text,
  price_monthly numeric(12,2) NOT NULL DEFAULT 0,
  price_quarterly numeric(12,2) NOT NULL DEFAULT 0,
  price_yearly numeric(12,2) NOT NULL DEFAULT 0,
  trial_days integer NOT NULL DEFAULT 0,
  features jsonb NOT NULL DEFAULT '[]'::jsonb,
  max_clients integer,
  max_trainers integer,
  max_branches integer,
  is_active boolean NOT NULL DEFAULT true,
  sort_order integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE platform.tenants (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  product_id uuid NOT NULL REFERENCES platform.products(id),
  name text NOT NULL,
  slug text NOT NULL UNIQUE,
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','active','suspended','inactive')),
  gym_type text,
  email text,
  phone text,
  city text,
  state text,
  country text NOT NULL DEFAULT 'India',
  approved_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);

CREATE TABLE platform.branding_settings (
  tenant_id uuid PRIMARY KEY REFERENCES platform.tenants(id) ON DELETE CASCADE,
  tagline text,
  hero_title text,
  hero_subtitle text,
  about text,
  primary_color text NOT NULL DEFAULT '#6FCF3F',
  secondary_color text NOT NULL DEFAULT '#0B1220',
  accent_color text NOT NULL DEFAULT '#22C55E',
  logo_url text,
  hero_image_url text,
  contact_email text,
  contact_phone text,
  address text,
  instagram text,
  facebook text,
  youtube text,
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE platform.tenant_domains (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  domain text NOT NULL UNIQUE,
  is_primary boolean NOT NULL DEFAULT false,
  verified boolean NOT NULL DEFAULT false,
  verification_token text NOT NULL,
  verified_at timestamptz,
  ssl_status text NOT NULL DEFAULT 'pending',
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE platform.users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email text NOT NULL,
  full_name text NOT NULL,
  phone text,
  password_hash text NOT NULL,
  avatar_url text,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','deleted')),
  last_login_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
CREATE UNIQUE INDEX users_email_lower_uidx ON platform.users (lower(email));

CREATE TABLE platform.roles (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code text NOT NULL UNIQUE,
  name text NOT NULL,
  scope text NOT NULL CHECK (scope IN ('platform','tenant','app')),
  description text
);

CREATE TABLE platform.permissions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code text NOT NULL UNIQUE,
  name text NOT NULL,
  description text
);

CREATE TABLE platform.role_permissions (
  role_id uuid NOT NULL REFERENCES platform.roles(id) ON DELETE CASCADE,
  permission_id uuid NOT NULL REFERENCES platform.permissions(id) ON DELETE CASCADE,
  PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE platform.user_roles (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  role_id uuid NOT NULL REFERENCES platform.roles(id),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  branch_id uuid,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX user_roles_unique_idx ON platform.user_roles (user_id, role_id, (COALESCE(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid)));

CREATE TABLE platform.tenant_memberships (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  role_code text NOT NULL,
  branch_id uuid,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','invited','suspended','left')),
  joined_at timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, user_id)
);

CREATE TABLE platform.subscriptions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  plan_id uuid NOT NULL REFERENCES platform.plans(id),
  audience text NOT NULL CHECK (audience IN ('gym','individual')),
  status text NOT NULL DEFAULT 'trialing' CHECK (status IN ('trialing','active','past_due','cancelled','paused')),
  billing_cycle text NOT NULL DEFAULT 'monthly' CHECK (billing_cycle IN ('monthly','quarterly','yearly')),
  amount numeric(12,2) NOT NULL DEFAULT 0,
  started_at timestamptz NOT NULL DEFAULT now(),
  current_period_start timestamptz NOT NULL DEFAULT now(),
  current_period_end timestamptz NOT NULL DEFAULT now(),
  trial_ends_at timestamptz,
  cancel_at_period_end boolean NOT NULL DEFAULT false,
  cancelled_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CHECK (tenant_id IS NOT NULL OR user_id IS NOT NULL)
);
CREATE INDEX subscriptions_tenant_idx ON platform.subscriptions (tenant_id);
CREATE INDEX subscriptions_user_idx ON platform.subscriptions (user_id);

CREATE TABLE platform.invoices (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  number text NOT NULL UNIQUE,
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE SET NULL,
  user_id uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  subscription_id uuid REFERENCES platform.subscriptions(id) ON DELETE SET NULL,
  reference_type text NOT NULL DEFAULT 'subscription' CHECK (reference_type IN ('subscription','membership')),
  reference_id uuid,
  description text NOT NULL,
  line_items jsonb NOT NULL DEFAULT '[]'::jsonb,
  subtotal numeric(12,2) NOT NULL DEFAULT 0,
  discount numeric(12,2) NOT NULL DEFAULT 0,
  tax numeric(12,2) NOT NULL DEFAULT 0,
  total numeric(12,2) NOT NULL DEFAULT 0,
  currency text NOT NULL DEFAULT 'INR',
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','paid','failed','cancelled','refunded')),
  due_date date NOT NULL DEFAULT CURRENT_DATE,
  issued_at timestamptz NOT NULL DEFAULT now(),
  paid_at timestamptz,
  payment_method text,
  notes text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX invoices_tenant_idx ON platform.invoices (tenant_id);
CREATE INDEX invoices_user_idx ON platform.invoices (user_id);
CREATE INDEX invoices_reference_idx ON platform.invoices (reference_type, reference_id);

CREATE TABLE platform.payments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  invoice_id uuid NOT NULL REFERENCES platform.invoices(id) ON DELETE CASCADE,
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE SET NULL,
  user_id uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  amount numeric(12,2) NOT NULL,
  currency text NOT NULL DEFAULT 'INR',
  provider text NOT NULL DEFAULT 'sandbox' CHECK (provider IN ('sandbox','razorpay')),
  provider_order_id text,
  provider_payment_id text,
  method text,
  status text NOT NULL DEFAULT 'created' CHECK (status IN ('created','paid','failed','refunded')),
  failure_reason text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX payments_tenant_idx ON platform.payments (tenant_id);
CREATE INDEX payments_invoice_idx ON platform.payments (invoice_id);

CREATE TABLE platform.audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE SET NULL,
  actor_user_id uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  actor_email text,
  action text NOT NULL,
  entity_type text,
  entity_id text,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  ip text,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_tenant_idx ON platform.audit_logs (tenant_id, created_at DESC);
CREATE INDEX audit_logs_created_idx ON platform.audit_logs (created_at DESC);

CREATE TABLE platform.notifications (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  type text NOT NULL,
  title text NOT NULL,
  body text NOT NULL,
  link text,
  channel text NOT NULL DEFAULT 'in_app',
  is_read boolean NOT NULL DEFAULT false,
  dedupe_key text,
  created_at timestamptz NOT NULL DEFAULT now(),
  read_at timestamptz
);
CREATE INDEX notifications_user_idx ON platform.notifications (user_id, created_at DESC);
CREATE UNIQUE INDEX notifications_dedupe_uidx ON platform.notifications (user_id, dedupe_key) WHERE dedupe_key IS NOT NULL;

CREATE TABLE platform.notification_deliveries (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  notification_id uuid NOT NULL REFERENCES platform.notifications(id) ON DELETE CASCADE,
  channel text NOT NULL CHECK (channel IN ('in_app','email','sms','push')),
  status text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','sent','failed','skipped')),
  provider text,
  recipient text,
  error text,
  created_at timestamptz NOT NULL DEFAULT now(),
  sent_at timestamptz
);

CREATE TABLE platform.feature_flags (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code text NOT NULL UNIQUE,
  name text NOT NULL,
  description text,
  is_enabled boolean NOT NULL DEFAULT false,
  audience text NOT NULL DEFAULT 'all',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE platform.support_tickets (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE SET NULL,
  user_id uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  subject text NOT NULL,
  body text NOT NULL,
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','in_progress','resolved','closed')),
  priority text NOT NULL DEFAULT 'normal' CHECK (priority IN ('low','normal','high','urgent')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- ============================================================
-- FITNESS PRODUCT SCHEMA
-- ============================================================

CREATE TABLE fitness.branches (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  name text NOT NULL,
  code text,
  address text,
  city text,
  state text,
  pincode text,
  phone text,
  email text,
  opening_time text,
  closing_time text,
  capacity integer,
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
CREATE INDEX branches_tenant_idx ON fitness.branches (tenant_id);

ALTER TABLE platform.user_roles
  ADD CONSTRAINT user_roles_branch_fk FOREIGN KEY (branch_id) REFERENCES fitness.branches(id) ON DELETE SET NULL;
ALTER TABLE platform.tenant_memberships
  ADD CONSTRAINT tenant_memberships_branch_fk FOREIGN KEY (branch_id) REFERENCES fitness.branches(id) ON DELETE SET NULL;

CREATE TABLE fitness.trainers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  branch_id uuid REFERENCES fitness.branches(id) ON DELETE SET NULL,
  kind text NOT NULL DEFAULT 'trainer' CHECK (kind IN ('trainer','nutritionist')),
  specialization text,
  bio text,
  experience_years integer NOT NULL DEFAULT 0,
  certification text,
  hourly_rate numeric(10,2) NOT NULL DEFAULT 0,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
CREATE UNIQUE INDEX trainers_tenant_user_uidx ON fitness.trainers (tenant_id, user_id);
CREATE INDEX trainers_tenant_idx ON fitness.trainers (tenant_id);

CREATE TABLE fitness.profiles (
  user_id uuid PRIMARY KEY REFERENCES platform.users(id) ON DELETE CASCADE,
  date_of_birth date,
  gender text,
  height_cm numeric(6,2),
  phone text,
  goal text,
  activity_level text,
  medical_notes text,
  health_consent boolean NOT NULL DEFAULT false,
  health_consent_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE fitness.clients (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  branch_id uuid REFERENCES fitness.branches(id) ON DELETE SET NULL,
  trainer_id uuid REFERENCES fitness.trainers(id) ON DELETE SET NULL,
  nutritionist_id uuid REFERENCES fitness.trainers(id) ON DELETE SET NULL,
  goal text,
  activity_level text,
  health_consent boolean NOT NULL DEFAULT false,
  health_consent_at timestamptz,
  medical_conditions text,
  injuries text,
  emergency_contact_name text,
  emergency_contact_phone text,
  address text,
  city text,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive','frozen','cancelled')),
  joining_date date NOT NULL DEFAULT CURRENT_DATE,
  notes text,
  created_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
CREATE INDEX clients_tenant_idx ON fitness.clients (tenant_id, status);
CREATE INDEX clients_user_idx ON fitness.clients (user_id);
CREATE UNIQUE INDEX clients_tenant_user_active_uidx ON fitness.clients (tenant_id, user_id) WHERE deleted_at IS NULL;

CREATE TABLE fitness.membership_plans (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  name text NOT NULL,
  description text,
  duration_months integer NOT NULL CHECK (duration_months > 0),
  price numeric(12,2) NOT NULL CHECK (price >= 0),
  joining_fee numeric(12,2) NOT NULL DEFAULT 0,
  pt_sessions integer NOT NULL DEFAULT 0,
  features jsonb NOT NULL DEFAULT '[]'::jsonb,
  is_active boolean NOT NULL DEFAULT true,
  sort_order integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX membership_plans_tenant_idx ON fitness.membership_plans (tenant_id);

CREATE TABLE fitness.offers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  code text NOT NULL,
  name text NOT NULL,
  discount_type text NOT NULL CHECK (discount_type IN ('percent','fixed')),
  discount_value numeric(12,2) NOT NULL CHECK (discount_value > 0),
  valid_from date NOT NULL DEFAULT CURRENT_DATE,
  valid_until date,
  max_uses integer,
  used_count integer NOT NULL DEFAULT 0,
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, code)
);

CREATE TABLE fitness.client_memberships (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  client_id uuid NOT NULL REFERENCES fitness.clients(id) ON DELETE CASCADE,
  plan_id uuid NOT NULL REFERENCES fitness.membership_plans(id),
  start_date date NOT NULL DEFAULT CURRENT_DATE,
  end_date date NOT NULL,
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','active','frozen','expired','cancelled')),
  price numeric(12,2) NOT NULL DEFAULT 0,
  discount numeric(12,2) NOT NULL DEFAULT 0,
  total numeric(12,2) NOT NULL DEFAULT 0,
  amount_paid numeric(12,2) NOT NULL DEFAULT 0,
  freeze_start date,
  freeze_end date,
  auto_renew boolean NOT NULL DEFAULT false,
  created_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX client_memberships_tenant_idx ON fitness.client_memberships (tenant_id, status);
CREATE INDEX client_memberships_client_idx ON fitness.client_memberships (client_id);

CREATE TABLE fitness.measurements (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  client_id uuid REFERENCES fitness.clients(id) ON DELETE CASCADE,
  weight_kg numeric(6,2),
  height_cm numeric(6,2),
  body_fat_pct numeric(5,2),
  muscle_mass_kg numeric(6,2),
  waist_cm numeric(6,2),
  chest_cm numeric(6,2),
  hip_cm numeric(6,2),
  arm_cm numeric(6,2),
  thigh_cm numeric(6,2),
  bmi numeric(6,2),
  notes text,
  recorded_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  recorded_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX measurements_user_idx ON fitness.measurements (user_id, recorded_at DESC);
CREATE INDEX measurements_client_idx ON fitness.measurements (client_id, recorded_at DESC);

CREATE TABLE fitness.goals (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  client_id uuid REFERENCES fitness.clients(id) ON DELETE CASCADE,
  title text NOT NULL,
  goal_type text NOT NULL DEFAULT 'custom',
  target_value numeric(12,2),
  current_value numeric(12,2) NOT NULL DEFAULT 0,
  unit text,
  target_date date,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','completed','archived')),
  created_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX goals_user_idx ON fitness.goals (user_id, status);

CREATE TABLE fitness.activity_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  client_id uuid REFERENCES fitness.clients(id) ON DELETE CASCADE,
  log_date date NOT NULL DEFAULT CURRENT_DATE,
  steps integer NOT NULL DEFAULT 0,
  active_minutes integer NOT NULL DEFAULT 0,
  calories_burned integer NOT NULL DEFAULT 0,
  notes text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, log_date)
);

CREATE TABLE fitness.attendance (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  client_id uuid NOT NULL REFERENCES fitness.clients(id) ON DELETE CASCADE,
  branch_id uuid REFERENCES fitness.branches(id) ON DELETE SET NULL,
  check_in_at timestamptz NOT NULL DEFAULT now(),
  check_out_at timestamptz,
  method text NOT NULL DEFAULT 'manual' CHECK (method IN ('manual','self','qr')),
  recorded_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  notes text
);
CREATE INDEX attendance_tenant_idx ON fitness.attendance (tenant_id, check_in_at DESC);
CREATE INDEX attendance_client_idx ON fitness.attendance (client_id, check_in_at DESC);

CREATE TABLE fitness.hydration_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  client_id uuid REFERENCES fitness.clients(id) ON DELETE CASCADE,
  log_date date NOT NULL DEFAULT CURRENT_DATE,
  amount_ml integer NOT NULL CHECK (amount_ml > 0),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX hydration_user_idx ON fitness.hydration_logs (user_id, log_date);

CREATE TABLE fitness.nutrition_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  client_id uuid REFERENCES fitness.clients(id) ON DELETE CASCADE,
  log_date date NOT NULL DEFAULT CURRENT_DATE,
  meal_type text NOT NULL DEFAULT 'meal' CHECK (meal_type IN ('breakfast','lunch','dinner','snack','meal')),
  food_name text NOT NULL,
  calories numeric(8,2) NOT NULL DEFAULT 0,
  protein_g numeric(8,2) NOT NULL DEFAULT 0,
  carbs_g numeric(8,2) NOT NULL DEFAULT 0,
  fat_g numeric(8,2) NOT NULL DEFAULT 0,
  notes text,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX nutrition_logs_user_idx ON fitness.nutrition_logs (user_id, log_date);

CREATE TABLE fitness.fitness_assessments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  client_id uuid REFERENCES fitness.clients(id) ON DELETE CASCADE,
  pushups integer NOT NULL DEFAULT 0,
  situps integer NOT NULL DEFAULT 0,
  squats integer NOT NULL DEFAULT 0,
  plank_seconds integer NOT NULL DEFAULT 0,
  resting_heart_rate integer,
  run_1600m_seconds integer,
  flexibility_cm numeric(5,1),
  score integer NOT NULL DEFAULT 0,
  notes text,
  assessed_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  assessed_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX assessments_user_idx ON fitness.fitness_assessments (user_id, assessed_at DESC);

CREATE TABLE fitness.exercises (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  name text NOT NULL,
  muscle_group text NOT NULL,
  equipment text,
  difficulty text NOT NULL DEFAULT 'beginner' CHECK (difficulty IN ('beginner','intermediate','advanced')),
  instructions text,
  video_url text,
  is_global boolean NOT NULL DEFAULT false,
  created_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
CREATE INDEX exercises_tenant_idx ON fitness.exercises (tenant_id);

CREATE TABLE fitness.workout_plans (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  owner_user_id uuid REFERENCES platform.users(id) ON DELETE CASCADE,
  name text NOT NULL,
  description text,
  goal text,
  difficulty text NOT NULL DEFAULT 'beginner' CHECK (difficulty IN ('beginner','intermediate','advanced')),
  weeks integer NOT NULL DEFAULT 4,
  days_per_week integer NOT NULL DEFAULT 3,
  is_template boolean NOT NULL DEFAULT false,
  is_global boolean NOT NULL DEFAULT false,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','draft','archived')),
  created_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
CREATE INDEX workout_plans_tenant_idx ON fitness.workout_plans (tenant_id);
CREATE INDEX workout_plans_owner_idx ON fitness.workout_plans (owner_user_id);

CREATE TABLE fitness.workout_plan_days (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  plan_id uuid NOT NULL REFERENCES fitness.workout_plans(id) ON DELETE CASCADE,
  day_number integer NOT NULL,
  title text NOT NULL,
  focus text,
  is_rest boolean NOT NULL DEFAULT false,
  sort_order integer NOT NULL DEFAULT 0,
  UNIQUE (plan_id, day_number)
);
CREATE INDEX workout_plan_days_plan_idx ON fitness.workout_plan_days (plan_id);

CREATE TABLE fitness.workout_plan_exercises (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  day_id uuid NOT NULL REFERENCES fitness.workout_plan_days(id) ON DELETE CASCADE,
  exercise_id uuid REFERENCES fitness.exercises(id) ON DELETE SET NULL,
  name text NOT NULL,
  sets integer NOT NULL DEFAULT 3,
  reps text NOT NULL DEFAULT '10',
  rest_seconds integer NOT NULL DEFAULT 45,
  weight_kg numeric(6,2),
  duration_mins integer,
  notes text,
  sort_order integer NOT NULL DEFAULT 0
);
CREATE INDEX workout_plan_exercises_day_idx ON fitness.workout_plan_exercises (day_id);

CREATE TABLE fitness.client_workout_plans (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  client_id uuid NOT NULL REFERENCES fitness.clients(id) ON DELETE CASCADE,
  plan_id uuid NOT NULL REFERENCES fitness.workout_plans(id) ON DELETE CASCADE,
  assigned_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  assigned_at timestamptz NOT NULL DEFAULT now(),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','completed','archived')),
  UNIQUE (client_id, plan_id)
);
CREATE INDEX client_workout_plans_client_idx ON fitness.client_workout_plans (client_id, status);

CREATE TABLE fitness.workout_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  client_id uuid REFERENCES fitness.clients(id) ON DELETE CASCADE,
  plan_id uuid REFERENCES fitness.workout_plans(id) ON DELETE SET NULL,
  day_id uuid REFERENCES fitness.workout_plan_days(id) ON DELETE SET NULL,
  workout_name text NOT NULL,
  duration_mins integer NOT NULL DEFAULT 30,
  calories_burned integer NOT NULL DEFAULT 0,
  exercises jsonb NOT NULL DEFAULT '[]'::jsonb,
  notes text,
  trainer_feedback text,
  feedback_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  feedback_at timestamptz,
  completed_at timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX workout_logs_user_idx ON fitness.workout_logs (user_id, completed_at DESC);
CREATE INDEX workout_logs_client_idx ON fitness.workout_logs (client_id, completed_at DESC);

CREATE TABLE fitness.diet_plans (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  owner_user_id uuid REFERENCES platform.users(id) ON DELETE CASCADE,
  name text NOT NULL,
  description text,
  goal text,
  target_calories integer NOT NULL DEFAULT 1800,
  target_protein_g integer NOT NULL DEFAULT 100,
  target_carbs_g integer NOT NULL DEFAULT 200,
  target_fat_g integer NOT NULL DEFAULT 55,
  is_template boolean NOT NULL DEFAULT false,
  is_global boolean NOT NULL DEFAULT false,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','draft','archived')),
  created_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
CREATE INDEX diet_plans_tenant_idx ON fitness.diet_plans (tenant_id);

CREATE TABLE fitness.diet_plan_meals (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  diet_plan_id uuid NOT NULL REFERENCES fitness.diet_plans(id) ON DELETE CASCADE,
  day_number integer NOT NULL DEFAULT 0,
  meal_type text NOT NULL DEFAULT 'meal',
  title text NOT NULL,
  description text,
  calories integer NOT NULL DEFAULT 0,
  protein_g integer NOT NULL DEFAULT 0,
  carbs_g integer NOT NULL DEFAULT 0,
  fat_g integer NOT NULL DEFAULT 0,
  time text,
  sort_order integer NOT NULL DEFAULT 0
);
CREATE INDEX diet_plan_meals_plan_idx ON fitness.diet_plan_meals (diet_plan_id);

CREATE TABLE fitness.client_diet_plans (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  client_id uuid NOT NULL REFERENCES fitness.clients(id) ON DELETE CASCADE,
  plan_id uuid NOT NULL REFERENCES fitness.diet_plans(id) ON DELETE CASCADE,
  assigned_by uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  assigned_at timestamptz NOT NULL DEFAULT now(),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','completed','archived')),
  UNIQUE (client_id, plan_id)
);
CREATE INDEX client_diet_plans_client_idx ON fitness.client_diet_plans (client_id, status);

CREATE TABLE fitness.messages (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  client_id uuid NOT NULL REFERENCES fitness.clients(id) ON DELETE CASCADE,
  from_user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  to_user_id uuid NOT NULL REFERENCES platform.users(id) ON DELETE CASCADE,
  body text NOT NULL,
  read_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX messages_client_idx ON fitness.messages (tenant_id, client_id, created_at);

CREATE TABLE fitness.announcements (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id) ON DELETE CASCADE,
  sender_id uuid REFERENCES platform.users(id) ON DELETE SET NULL,
  title text NOT NULL,
  body text NOT NULL,
  audience text NOT NULL DEFAULT 'clients' CHECK (audience IN ('clients','trainers','all')),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE fitness.content_articles (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES platform.tenants(id) ON DELETE CASCADE,
  title text NOT NULL,
  slug text NOT NULL UNIQUE,
  category text NOT NULL DEFAULT 'Fitness',
  excerpt text,
  body text NOT NULL,
  cover_image text,
  is_premium boolean NOT NULL DEFAULT false,
  is_published boolean NOT NULL DEFAULT true,
  author_name text,
  read_minutes integer NOT NULL DEFAULT 4,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE fitness.user_preferences (
  user_id uuid PRIMARY KEY REFERENCES platform.users(id) ON DELETE CASCADE,
  email_notifications boolean NOT NULL DEFAULT true,
  sms_notifications boolean NOT NULL DEFAULT false,
  push_notifications boolean NOT NULL DEFAULT true,
  workout_reminders boolean NOT NULL DEFAULT true,
  updated_at timestamptz NOT NULL DEFAULT now()
);
