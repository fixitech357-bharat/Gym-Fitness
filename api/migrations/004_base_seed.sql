-- JourneyFitDaily - base reference data: products, plans, RBAC, exercises, templates, content

INSERT INTO platform.products (code, name, description) VALUES
  ('fitness', 'JourneyFitDaily', 'White-label gym management SaaS and direct-to-consumer fitness platform')
ON CONFLICT (code) DO NOTHING;

INSERT INTO platform.plans (product_id, code, name, audience, description, price_monthly, price_quarterly, price_yearly, trial_days, features, max_clients, max_trainers, max_branches, sort_order)
SELECT p.id, v.code, v.name, v.audience, v.description, v.monthly, v.quarterly, v.yearly, v.trial_days, v.features::jsonb, v.max_clients, v.max_trainers, v.max_branches, v.sort_order
FROM platform.products p,
(VALUES
  ('individual_free', 'Starter', 'individual', 'Everything you need to start moving, free forever.', 0, 0, 0, 0,
    '["BMI, weight and body measurement tracking","Workout logging and exercise library","Basic progress charts","Daily activity and water tracking","Global workout templates"]', NULL, NULL, NULL, 1),
  ('individual_pro', 'Pro', 'individual', 'Guided plans, deeper insights and premium learning.', 499, 1299, 4499, 7,
    '["Everything in Free","Premium guided workout plans","Personalised nutrition targets","Advanced weekly and monthly reports","All premium educational content","Priority reminders and streak insights"]', NULL, NULL, NULL, 2),
  ('gym_starter', 'Starter', 'gym', 'For single-location gyms getting started digitally.', 1999, 5399, 19990, 14,
    '["Up to 100 active members","3 trainers and 1 branch","White-label public website","Membership plans and invoices","Attendance and core reports"]', 100, 3, 1, 1),
  ('gym_growth', 'Growth', 'gym', 'For growing gyms and multi-branch fitness businesses.', 4999, 13499, 49990, 14,
    '["Up to 1,000 active members","15 trainers and 5 branches","Custom domain and full branding","Automated reminders and notifications","Advanced analytics and revenue reports"]', 1000, 15, 5, 2),
  ('gym_enterprise', 'Enterprise', 'gym', 'For large fitness chains with custom requirements.', 9999, 26999, 99990, 14,
    '["Unlimited members, trainers and branches","Dedicated onboarding and priority support","Custom SLA and data export","API access and integrations","Multi-branch performance analytics"]', NULL, NULL, NULL, 3)
) AS v(code, name, audience, description, monthly, quarterly, yearly, trial_days, features, max_clients, max_trainers, max_branches, sort_order)
WHERE p.code = 'fitness'
ON CONFLICT (code) DO NOTHING;

INSERT INTO platform.permissions (code, name, description) VALUES
  ('platform.overview', 'View platform overview', 'See central platform metrics and health'),
  ('platform.tenants.manage', 'Manage tenants', 'Create, approve, suspend and manage gym tenants'),
  ('platform.users.manage', 'Manage users', 'View and manage all platform users'),
  ('platform.subscriptions.manage', 'Manage subscriptions', 'Manage gym and individual subscriptions'),
  ('platform.plans.manage', 'Manage plans and pricing', 'Create and edit platform pricing plans'),
  ('platform.billing.manage', 'Manage billing', 'View and manage invoices and payments'),
  ('platform.support.manage', 'Manage support', 'Handle support tickets and requests'),
  ('platform.content.manage', 'Manage content', 'Manage educational content and product messaging'),
  ('platform.analytics.view', 'View platform analytics', 'View cross-product analytics'),
  ('platform.audit.view', 'View audit logs', 'View and filter audit and security events'),
  ('platform.settings.manage', 'Manage platform settings', 'Feature flags, integrations and global configuration'),
  ('gym.dashboard.view', 'View gym dashboard', 'Access the gym or trainer workspace dashboard'),
  ('gym.settings.view', 'View gym settings', 'View gym profile, branding and branches'),
  ('gym.settings.manage', 'Manage gym settings', 'Edit the gym profile and operating details'),
  ('gym.branding.manage', 'Manage branding', 'Edit white-label branding, logo and website content'),
  ('gym.domains.manage', 'Manage domains', 'Add and verify custom domains'),
  ('gym.branches.manage', 'Manage branches', 'Create and edit gym branches'),
  ('gym.staff.manage', 'Manage staff', 'Create and manage gym administrators and branch managers'),
  ('gym.subscription.manage', 'Manage gym subscription', 'Change the gym SaaS plan and billing cycle'),
  ('gym.offers.manage', 'Manage offers', 'Create and manage discounts and promotional offers'),
  ('clients.view_all', 'View all clients', 'View clients across all branches of the gym'),
  ('clients.view_branch', 'View branch clients', 'View clients in the assigned branch only'),
  ('clients.view_assigned', 'View assigned clients', 'View clients assigned to the staff member'),
  ('clients.manage', 'Manage clients', 'Add, edit and deactivate clients'),
  ('clients.health.view', 'View client health data', 'View consented health notes and measurements'),
  ('clients.measurements.manage', 'Manage measurements', 'Record and update client measurements'),
  ('trainers.view', 'View trainers', 'View trainers and nutritionists'),
  ('trainers.manage', 'Manage trainers', 'Add, edit and deactivate trainers and nutritionists'),
  ('memberships.manage', 'Manage memberships', 'Create, renew, freeze and cancel memberships'),
  ('payments.manage', 'Manage payments', 'Record payments, pay invoices and manage offers'),
  ('workouts.view', 'View workouts', 'View workout plans and exercise library'),
  ('workouts.manage', 'Manage workouts', 'Create and edit workout plans and exercises'),
  ('workouts.assign', 'Assign workouts', 'Assign workout plans to clients'),
  ('nutrition.view', 'View nutrition', 'View diet plans and nutrition logs'),
  ('nutrition.manage', 'Manage nutrition', 'Create and edit diet plans'),
  ('nutrition.assign', 'Assign nutrition', 'Assign diet plans to clients'),
  ('attendance.manage', 'Manage attendance', 'Record and view attendance and check-ins'),
  ('reports.view', 'View reports', 'View gym reports and analytics'),
  ('messages.use', 'Use messages', 'Message clients and staff'),
  ('notifications.use', 'Use notifications', 'View and manage notifications'),
  ('app.use', 'Use fitness app', 'Access personal fitness portal'),
  ('app.workouts.log', 'Log workouts', 'Log workouts in the fitness portal'),
  ('app.nutrition.log', 'Log nutrition', 'Log food, water and activity in the fitness portal'),
  ('app.progress.manage', 'Manage progress', 'Record measurements, goals and assessments'),
  ('app.messages.use', 'Message coach', 'Message an assigned trainer or nutritionist'),
  ('app.premium.content', 'Access premium content', 'Access premium educational fitness content')
ON CONFLICT (code) DO NOTHING;

INSERT INTO platform.roles (code, name, scope, description) VALUES
  ('super_admin', 'Super Admin', 'platform', 'Full control of the central platform'),
  ('platform_admin', 'Platform Administrator', 'platform', 'Day-to-day platform administration'),
  ('finance_admin', 'Finance Administrator', 'platform', 'Billing, invoices and financial reporting'),
  ('support_admin', 'Support Administrator', 'platform', 'Tenant onboarding and support'),
  ('content_admin', 'Content Administrator', 'platform', 'Educational content and messaging'),
  ('gym_owner', 'Gym Owner', 'tenant', 'Owner of a gym tenant'),
  ('gym_admin', 'Gym Admin', 'tenant', 'Gym operations administrator'),
  ('branch_manager', 'Branch Manager', 'tenant', 'Manager of a single branch'),
  ('trainer', 'Trainer', 'tenant', 'Fitness trainer working with assigned clients'),
  ('nutritionist', 'Nutritionist', 'tenant', 'Nutrition professional working with assigned clients'),
  ('gym_client', 'Gym Client', 'app', 'Member of a gym using the fitness portal'),
  ('independent_user', 'Independent Fitness User', 'app', 'Direct-to-consumer fitness app user')
ON CONFLICT (code) DO NOTHING;

-- Super Admin gets every permission
INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r CROSS JOIN platform.permissions p WHERE r.code = 'super_admin'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p
  ON (p.code LIKE 'platform.%' OR p.code = 'app.use')
WHERE r.code = 'platform_admin'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p
  ON p.code IN ('platform.overview','platform.subscriptions.manage','platform.billing.manage','platform.analytics.view','platform.audit.view')
WHERE r.code = 'finance_admin'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p
  ON p.code IN ('platform.overview','platform.tenants.manage','platform.users.manage','platform.support.manage','platform.audit.view')
WHERE r.code = 'support_admin'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p
  ON p.code IN ('platform.overview','platform.content.manage','platform.analytics.view')
WHERE r.code = 'content_admin'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p
  ON (p.code LIKE 'gym.%' OR p.code LIKE 'clients.%' OR p.code LIKE 'trainers.%' OR p.code LIKE 'memberships.%'
      OR p.code IN ('payments.manage','attendance.manage','reports.view','messages.use','notifications.use')
      OR p.code LIKE 'workouts.%' OR p.code LIKE 'nutrition.%'
      OR p.code IN ('app.use','app.workouts.log','app.nutrition.log','app.progress.manage','app.messages.use'))
WHERE r.code = 'gym_owner'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT rp.role_id, rp.permission_id FROM platform.role_permissions rp
JOIN platform.roles owner_role ON owner_role.id = rp.role_id AND owner_role.code = 'gym_owner'
JOIN platform.roles admin_role ON admin_role.code = 'gym_admin'
JOIN platform.permissions p ON p.id = rp.permission_id
WHERE p.code NOT IN ('gym.subscription.manage','gym.domains.manage','platform.overview')
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p ON p.code = ANY (ARRAY[
  'gym.dashboard.view','gym.settings.view','gym.offers.manage','clients.view_branch','clients.manage','clients.health.view',
  'clients.measurements.manage','trainers.view','memberships.manage','payments.manage','workouts.view','workouts.assign',
  'nutrition.view','nutrition.assign','attendance.manage','reports.view','messages.use','notifications.use',
  'app.use','app.workouts.log','app.nutrition.log','app.progress.manage','app.messages.use'
]) WHERE r.code = 'branch_manager'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p ON p.code = ANY (ARRAY[
  'gym.dashboard.view','gym.settings.view','clients.view_assigned','clients.health.view','clients.measurements.manage',
  'trainers.view','workouts.view','workouts.manage','workouts.assign','nutrition.view','nutrition.assign','messages.use',
  'notifications.use','reports.view','app.use','app.workouts.log','app.nutrition.log','app.progress.manage','app.messages.use'
]) WHERE r.code = 'trainer'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p ON p.code = ANY (ARRAY[
  'gym.dashboard.view','gym.settings.view','clients.view_assigned','clients.health.view','clients.measurements.manage',
  'nutrition.view','nutrition.manage','nutrition.assign','workouts.view','messages.use','notifications.use','reports.view',
  'app.use','app.workouts.log','app.nutrition.log','app.progress.manage','app.messages.use'
]) WHERE r.code = 'nutritionist'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p ON p.code = ANY (ARRAY[
  'app.use','app.workouts.log','app.nutrition.log','app.progress.manage','app.messages.use'
]) WHERE r.code = 'gym_client'
ON CONFLICT DO NOTHING;

INSERT INTO platform.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM platform.roles r JOIN platform.permissions p ON p.code = ANY (ARRAY[
  'app.use','app.workouts.log','app.nutrition.log','app.progress.manage','app.messages.use','app.premium.content'
]) WHERE r.code = 'independent_user'
ON CONFLICT DO NOTHING;

INSERT INTO platform.feature_flags (code, name, description, is_enabled, audience) VALUES
  ('online_payments', 'Online payments', 'Accept Razorpay live payments. When off, the built-in sandbox checkout is used.', true, 'all'),
  ('custom_domains', 'Custom domains', 'Allow gyms to connect their own domain names.', true, 'gyms'),
  ('d2c_premium', 'Pro fitness subscriptions', 'Sell monthly, quarterly and annual Pro plans to individual users.', true, 'individual'),
  ('email_delivery', 'Email delivery', 'Send notification emails through the configured SMTP server.', false, 'all'),
  ('sms_delivery', 'SMS delivery', 'Send reminder SMS through the configured gateway.', false, 'all'),
  ('push_delivery', 'Push notifications', 'Deliver push notifications to mobile devices.', false, 'all'),
  ('ai_coach', 'AI fitness coach', 'Experimental AI coaching assistant (future feature).', false, 'individual')
ON CONFLICT (code) DO NOTHING;

-- ---------- global exercise library ----------
INSERT INTO fitness.exercises (id, name, muscle_group, equipment, difficulty, instructions, is_global) VALUES
  ('e0000000-0000-4000-8000-000000000001', 'Push-Up', 'Chest', 'Bodyweight', 'beginner', 'Start in a high plank with hands under shoulders. Lower your chest until elbows reach about 90 degrees. Push the floor away and return to the start. Keep your core tight and hips level.', true),
  ('e0000000-0000-4000-8000-000000000002', 'Bench Press', 'Chest', 'Barbell', 'intermediate', 'Lie on a flat bench with feet planted. Grip the bar slightly wider than shoulders. Lower it to mid-chest with control and press it up without bouncing.', true),
  ('e0000000-0000-4000-8000-000000000003', 'Incline Dumbbell Press', 'Chest', 'Dumbbells', 'intermediate', 'Set a bench to 30-45 degrees. Press two dumbbells above your chest, lower to the sides of your chest, then press back up.', true),
  ('e0000000-0000-4000-8000-000000000004', 'Dumbbell Fly', 'Chest', 'Dumbbells', 'beginner', 'Lie flat with dumbbells above your chest and a soft bend in the elbows. Open your arms wide until you feel a chest stretch, then bring them back together.', true),
  ('e0000000-0000-4000-8000-000000000005', 'Pull-Up', 'Back', 'Bodyweight', 'intermediate', 'Hang from a bar with palms facing away. Pull your chest toward the bar by driving elbows down. Lower slowly to a full hang.', true),
  ('e0000000-0000-4000-8000-000000000006', 'Lat Pulldown', 'Back', 'Cable', 'beginner', 'Sit tall and grip the bar wide. Pull it toward your upper chest while squeezing your shoulder blades down. Return slowly.', true),
  ('e0000000-0000-4000-8000-000000000007', 'Bent-Over Barbell Row', 'Back', 'Barbell', 'intermediate', 'Hinge at the hips with a flat back. Pull the bar toward your lower ribs and squeeze your back. Lower with control.', true),
  ('e0000000-0000-4000-8000-000000000008', 'Seated Cable Row', 'Back', 'Cable', 'beginner', 'Sit with knees slightly bent and back neutral. Pull the handle to your abdomen, squeeze, then extend slowly.', true),
  ('e0000000-0000-4000-8000-000000000009', 'Overhead Shoulder Press', 'Shoulders', 'Barbell or Dumbbells', 'intermediate', 'Stand tall with the weight at shoulder height. Press overhead until arms are straight. Lower to shoulders with control and keep ribs down.', true),
  ('e0000000-0000-4000-8000-000000000010', 'Lateral Raise', 'Shoulders', 'Dumbbells', 'beginner', 'Hold light dumbbells at your sides. Raise arms out to shoulder height with a slight elbow bend. Lower slowly.', true),
  ('e0000000-0000-4000-8000-000000000011', 'Bicep Curl', 'Arms', 'Dumbbells', 'beginner', 'Stand with arms at your sides and palms forward. Curl the weights to your shoulders without swinging. Lower slowly.', true),
  ('e0000000-0000-4000-8000-000000000012', 'Tricep Rope Pushdown', 'Arms', 'Cable', 'beginner', 'Hold a rope at chest height with elbows pinned to your sides. Extend your arms down and split the rope at the bottom. Return slowly.', true),
  ('e0000000-0000-4000-8000-000000000013', 'Tricep Dip', 'Arms', 'Bench', 'intermediate', 'Place hands on a bench behind you. Lower your hips by bending your elbows to about 90 degrees and press back up.', true),
  ('e0000000-0000-4000-8000-000000000014', 'Squat', 'Legs', 'Bodyweight or Barbell', 'beginner', 'Stand with feet shoulder-width apart. Sit hips back and down until thighs are near parallel. Drive through your whole foot to stand.', true),
  ('e0000000-0000-4000-8000-000000000015', 'Romanian Deadlift', 'Legs', 'Barbell or Dumbbells', 'intermediate', 'Hold the weight in front of your thighs with soft knees. Push hips back and slide the weight down your legs. Squeeze glutes to stand tall.', true),
  ('e0000000-0000-4000-8000-000000000016', 'Leg Press', 'Legs', 'Machine', 'beginner', 'Sit with feet flat on the platform. Lower the platform until knees reach about 90 degrees and press through your feet without locking knees.', true),
  ('e0000000-0000-4000-8000-000000000017', 'Walking Lunge', 'Legs', 'Bodyweight or Dumbbells', 'beginner', 'Step forward and lower your back knee toward the floor. Push through the front foot to stand and step through with the other leg.', true),
  ('e0000000-0000-4000-8000-000000000018', 'Leg Curl', 'Legs', 'Machine', 'beginner', 'Lie face down or sit on the machine with the pad behind your ankles. Curl your heels toward your glutes and lower slowly.', true),
  ('e0000000-0000-4000-8000-000000000019', 'Standing Calf Raise', 'Legs', 'Bodyweight or Machine', 'beginner', 'Stand tall and rise onto the balls of your feet. Pause at the top and lower heels slowly for a full stretch.', true),
  ('e0000000-0000-4000-8000-000000000020', 'Plank', 'Core', 'Bodyweight', 'beginner', 'Rest on forearms and toes with a straight line from head to heels. Brace your core and breathe steadily. Do not let hips sag.', true),
  ('e0000000-0000-4000-8000-000000000021', 'Crunch', 'Core', 'Bodyweight', 'beginner', 'Lie on your back with knees bent. Lift your shoulders off the floor by tightening your abs. Lower slowly without pulling your neck.', true),
  ('e0000000-0000-4000-8000-000000000022', 'Russian Twist', 'Core', 'Bodyweight or Medicine Ball', 'intermediate', 'Sit with knees bent and lean back slightly. Rotate your torso side to side with control while keeping your chest open.', true),
  ('e0000000-0000-4000-8000-000000000023', 'Mountain Climber', 'Core', 'Bodyweight', 'beginner', 'Start in a high plank. Drive one knee toward your chest, then switch quickly while keeping hips low and core braced.', true),
  ('e0000000-0000-4000-8000-000000000024', 'Burpee', 'Full Body', 'Bodyweight', 'advanced', 'From standing, squat and place hands down. Jump feet back to a plank, step or jump in, then stand and jump. Land softly.', true),
  ('e0000000-0000-4000-8000-000000000025', 'Jumping Jacks', 'Full Body', 'Bodyweight', 'beginner', 'Stand with feet together and arms at your sides. Jump feet wide as you raise arms overhead. Jump back to the start with a soft landing.', true),
  ('e0000000-0000-4000-8000-000000000026', 'Glute Bridge', 'Glutes', 'Bodyweight', 'beginner', 'Lie on your back with knees bent and feet flat. Squeeze glutes and lift your hips until your body forms a line from knees to shoulders. Lower slowly.', true),
  ('e0000000-0000-4000-8000-000000000027', 'Dead Bug', 'Core', 'Bodyweight', 'beginner', 'Lie on your back with arms up and knees bent at 90 degrees. Extend the opposite arm and leg slowly while keeping your lower back pressed down.', true),
  ('e0000000-0000-4000-8000-000000000028', 'Kettlebell Swing', 'Full Body', 'Kettlebell', 'intermediate', 'Hinge at the hips and hike the kettlebell back between your legs. Snap hips forward to swing it to chest height. Let it fall back into the hinge.', true),
  ('e0000000-0000-4000-8000-000000000029', 'Hip Thrust', 'Glutes', 'Barbell', 'intermediate', 'Rest your upper back on a bench with a padded bar across your hips. Drive through your heels to lift your hips until your torso is parallel to the floor. Squeeze glutes at the top.', true),
  ('e0000000-0000-4000-8000-000000000030', 'Treadmill Intervals', 'Cardio', 'Treadmill', 'intermediate', 'Warm up for 5 minutes. Alternate 1 minute of fast running with 2 minutes of easy walking or jogging. Repeat 6 rounds and cool down.', true),
  ('e0000000-0000-4000-8000-000000000031', 'Dumbbell Row', 'Back', 'Dumbbells', 'beginner', 'Support one hand on a bench and hinge forward. Pull the dumbbell toward your hip, squeeze your back, and lower slowly. Keep your back flat.', true)
ON CONFLICT (id) DO NOTHING;

-- ---------- global workout templates ----------
INSERT INTO fitness.workout_plans (id, name, description, goal, difficulty, weeks, days_per_week, is_template, is_global, status) VALUES
  ('aaaaaaaa-0000-4000-8000-000000000001', 'Full Body Burn', 'A beginner-friendly 3-day plan that builds strength and burns calories with simple full-body movements.', 'Fat Loss', 'beginner', 4, 3, true, true, 'active'),
  ('aaaaaaaa-0000-4000-8000-000000000002', 'Strength Builder 4-Day Split', 'An eight-week upper/lower split for building strength and lean muscle in the gym.', 'Muscle Gain', 'intermediate', 8, 4, true, true, 'active'),
  ('aaaaaaaa-0000-4000-8000-000000000003', 'Home HIIT Express', 'Short, equipment-free sessions that fit into a busy day. Move fast, rest little, and stay consistent.', 'Weight Loss', 'beginner', 6, 4, true, true, 'active')
ON CONFLICT (id) DO NOTHING;

INSERT INTO fitness.workout_plan_days (id, plan_id, day_number, title, focus, sort_order) VALUES
  ('a0000000-0000-4000-8000-000000000001', 'aaaaaaaa-0000-4000-8000-000000000001', 1, 'Day 1 - Full Body Strength', 'Full Body', 1),
  ('a0000000-0000-4000-8000-000000000002', 'aaaaaaaa-0000-4000-8000-000000000001', 2, 'Day 2 - Cardio & Core', 'Conditioning', 2),
  ('a0000000-0000-4000-8000-000000000003', 'aaaaaaaa-0000-4000-8000-000000000001', 3, 'Day 3 - Lower Body & Conditioning', 'Lower Body', 3),
  ('a0000000-0000-4000-8000-000000000011', 'aaaaaaaa-0000-4000-8000-000000000002', 1, 'Day 1 - Upper Strength', 'Back + Chest + Arms', 1),
  ('a0000000-0000-4000-8000-000000000012', 'aaaaaaaa-0000-4000-8000-000000000002', 2, 'Day 2 - Lower Strength', 'Legs + Core', 2),
  ('a0000000-0000-4000-8000-000000000013', 'aaaaaaaa-0000-4000-8000-000000000002', 3, 'Day 3 - Push & Core', 'Chest + Shoulders + Abs', 3),
  ('a0000000-0000-4000-8000-000000000014', 'aaaaaaaa-0000-4000-8000-000000000002', 4, 'Day 4 - Pull & Glutes', 'Back + Glutes', 4),
  ('a0000000-0000-4000-8000-000000000021', 'aaaaaaaa-0000-4000-8000-000000000003', 1, 'Day 1 - HIIT Ignite', 'Fat Burn', 1),
  ('a0000000-0000-4000-8000-000000000022', 'aaaaaaaa-0000-4000-8000-000000000003', 2, 'Day 2 - Core Crusher', 'Core', 2),
  ('a0000000-0000-4000-8000-000000000023', 'aaaaaaaa-0000-4000-8000-000000000003', 3, 'Day 3 - Lower Body Express', 'Legs + Glutes', 3),
  ('a0000000-0000-4000-8000-000000000024', 'aaaaaaaa-0000-4000-8000-000000000003', 4, 'Day 4 - Full Body Flow', 'Full Body', 4)
ON CONFLICT (id) DO NOTHING;

INSERT INTO fitness.workout_plan_exercises (day_id, exercise_id, name, sets, reps, rest_seconds, sort_order) VALUES
  ('a0000000-0000-4000-8000-000000000001', 'e0000000-0000-4000-8000-000000000001', 'Push-Up', 3, '10-12', 60, 1),
  ('a0000000-0000-4000-8000-000000000001', 'e0000000-0000-4000-8000-000000000014', 'Squat', 3, '15', 60, 2),
  ('a0000000-0000-4000-8000-000000000001', 'e0000000-0000-4000-8000-000000000031', 'Dumbbell Row', 3, '12', 60, 3),
  ('a0000000-0000-4000-8000-000000000001', 'e0000000-0000-4000-8000-000000000020', 'Plank', 3, '30-45 sec', 45, 4),
  ('a0000000-0000-4000-8000-000000000002', 'e0000000-0000-4000-8000-000000000025', 'Jumping Jacks', 3, '45 sec', 30, 1),
  ('a0000000-0000-4000-8000-000000000002', 'e0000000-0000-4000-8000-000000000023', 'Mountain Climber', 3, '30 sec', 30, 2),
  ('a0000000-0000-4000-8000-000000000002', 'e0000000-0000-4000-8000-000000000024', 'Burpee', 3, '8', 60, 3),
  ('a0000000-0000-4000-8000-000000000002', 'e0000000-0000-4000-8000-000000000022', 'Russian Twist', 3, '20', 45, 4),
  ('a0000000-0000-4000-8000-000000000002', 'e0000000-0000-4000-8000-000000000030', 'Treadmill Intervals', 1, '20 min', 0, 5),
  ('a0000000-0000-4000-8000-000000000003', 'e0000000-0000-4000-8000-000000000017', 'Walking Lunge', 3, '12 each', 60, 1),
  ('a0000000-0000-4000-8000-000000000003', 'e0000000-0000-4000-8000-000000000026', 'Glute Bridge', 3, '15', 45, 2),
  ('a0000000-0000-4000-8000-000000000003', 'e0000000-0000-4000-8000-000000000019', 'Standing Calf Raise', 3, '15', 45, 3),
  ('a0000000-0000-4000-8000-000000000003', 'e0000000-0000-4000-8000-000000000020', 'Plank', 3, '45 sec', 45, 4),
  ('a0000000-0000-4000-8000-000000000011', 'e0000000-0000-4000-8000-000000000002', 'Bench Press', 4, '8', 90, 1),
  ('a0000000-0000-4000-8000-000000000011', 'e0000000-0000-4000-8000-000000000007', 'Bent-Over Barbell Row', 4, '8', 90, 2),
  ('a0000000-0000-4000-8000-000000000011', 'e0000000-0000-4000-8000-000000000009', 'Overhead Shoulder Press', 3, '10', 75, 3),
  ('a0000000-0000-4000-8000-000000000011', 'e0000000-0000-4000-8000-000000000011', 'Bicep Curl', 3, '12', 60, 4),
  ('a0000000-0000-4000-8000-000000000011', 'e0000000-0000-4000-8000-000000000012', 'Tricep Rope Pushdown', 3, '12', 60, 5),
  ('a0000000-0000-4000-8000-000000000012', 'e0000000-0000-4000-8000-000000000014', 'Squat', 4, '8', 120, 1),
  ('a0000000-0000-4000-8000-000000000012', 'e0000000-0000-4000-8000-000000000015', 'Romanian Deadlift', 3, '10', 90, 2),
  ('a0000000-0000-4000-8000-000000000012', 'e0000000-0000-4000-8000-000000000016', 'Leg Press', 3, '10', 90, 3),
  ('a0000000-0000-4000-8000-000000000012', 'e0000000-0000-4000-8000-000000000019', 'Standing Calf Raise', 3, '15', 60, 4),
  ('a0000000-0000-4000-8000-000000000012', 'e0000000-0000-4000-8000-000000000020', 'Plank', 3, '45 sec', 45, 5),
  ('a0000000-0000-4000-8000-000000000013', 'e0000000-0000-4000-8000-000000000003', 'Incline Dumbbell Press', 3, '10', 75, 1),
  ('a0000000-0000-4000-8000-000000000013', 'e0000000-0000-4000-8000-000000000010', 'Lateral Raise', 3, '12', 60, 2),
  ('a0000000-0000-4000-8000-000000000013', 'e0000000-0000-4000-8000-000000000013', 'Tricep Dip', 3, '10', 60, 3),
  ('a0000000-0000-4000-8000-000000000013', 'e0000000-0000-4000-8000-000000000021', 'Crunch', 3, '20', 45, 4),
  ('a0000000-0000-4000-8000-000000000013', 'e0000000-0000-4000-8000-000000000023', 'Mountain Climber', 3, '30 sec', 45, 5),
  ('a0000000-0000-4000-8000-000000000014', 'e0000000-0000-4000-8000-000000000005', 'Pull-Up', 4, '6-8', 90, 1),
  ('a0000000-0000-4000-8000-000000000014', 'e0000000-0000-4000-8000-000000000006', 'Lat Pulldown', 3, '10', 75, 2),
  ('a0000000-0000-4000-8000-000000000014', 'e0000000-0000-4000-8000-000000000008', 'Seated Cable Row', 3, '10', 75, 3),
  ('a0000000-0000-4000-8000-000000000014', 'e0000000-0000-4000-8000-000000000029', 'Hip Thrust', 3, '12', 75, 4),
  ('a0000000-0000-4000-8000-000000000014', 'e0000000-0000-4000-8000-000000000028', 'Kettlebell Swing', 3, '15', 60, 5),
  ('a0000000-0000-4000-8000-000000000021', 'e0000000-0000-4000-8000-000000000025', 'Jumping Jacks', 3, '45 sec', 20, 1),
  ('a0000000-0000-4000-8000-000000000021', 'e0000000-0000-4000-8000-000000000024', 'Burpee', 3, '10', 40, 2),
  ('a0000000-0000-4000-8000-000000000021', 'e0000000-0000-4000-8000-000000000023', 'Mountain Climber', 3, '30 sec', 20, 3),
  ('a0000000-0000-4000-8000-000000000021', 'e0000000-0000-4000-8000-000000000014', 'Squat', 3, '20', 40, 4),
  ('a0000000-0000-4000-8000-000000000021', 'e0000000-0000-4000-8000-000000000020', 'Plank', 3, '40 sec', 30, 5),
  ('a0000000-0000-4000-8000-000000000022', 'e0000000-0000-4000-8000-000000000021', 'Crunch', 3, '20', 30, 1),
  ('a0000000-0000-4000-8000-000000000022', 'e0000000-0000-4000-8000-000000000022', 'Russian Twist', 3, '20', 30, 2),
  ('a0000000-0000-4000-8000-000000000022', 'e0000000-0000-4000-8000-000000000027', 'Dead Bug', 3, '12', 30, 3),
  ('a0000000-0000-4000-8000-000000000022', 'e0000000-0000-4000-8000-000000000020', 'Plank', 3, '45 sec', 30, 4),
  ('a0000000-0000-4000-8000-000000000022', 'e0000000-0000-4000-8000-000000000026', 'Glute Bridge', 3, '15', 30, 5),
  ('a0000000-0000-4000-8000-000000000023', 'e0000000-0000-4000-8000-000000000014', 'Squat', 4, '20', 40, 1),
  ('a0000000-0000-4000-8000-000000000023', 'e0000000-0000-4000-8000-000000000017', 'Walking Lunge', 3, '12 each', 40, 2),
  ('a0000000-0000-4000-8000-000000000023', 'e0000000-0000-4000-8000-000000000026', 'Glute Bridge', 3, '20', 30, 3),
  ('a0000000-0000-4000-8000-000000000023', 'e0000000-0000-4000-8000-000000000019', 'Standing Calf Raise', 3, '20', 30, 4),
  ('a0000000-0000-4000-8000-000000000024', 'e0000000-0000-4000-8000-000000000001', 'Push-Up', 3, '12', 40, 1),
  ('a0000000-0000-4000-8000-000000000024', 'e0000000-0000-4000-8000-000000000017', 'Walking Lunge', 3, '10 each', 40, 2),
  ('a0000000-0000-4000-8000-000000000024', 'e0000000-0000-4000-8000-000000000024', 'Burpee', 3, '8', 45, 3),
  ('a0000000-0000-4000-8000-000000000024', 'e0000000-0000-4000-8000-000000000023', 'Mountain Climber', 3, '30 sec', 30, 4),
  ('a0000000-0000-4000-8000-000000000024', 'e0000000-0000-4000-8000-000000000020', 'Plank', 3, '30 sec', 30, 5);

-- ---------- educational content ----------
INSERT INTO fitness.content_articles (title, slug, category, excerpt, body, is_premium, author_name, read_minutes) VALUES
  ('The 10-Minute Morning Mobility Routine', 'morning-mobility-routine', 'Mobility', 'Wake up stiff? These simple movements loosen your hips, shoulders and spine before the day begins.',
$body$Most people wake up after hours in one position. A short mobility session tells your joints and muscles that it is time to move. Ten minutes is enough.

Start with five slow breaths while lying on your back, then hug your knees toward your chest. Rock gently side to side for 30 seconds.

Move into cat-cow on all fours. Alternate arching and rounding your spine for 10 slow reps. Follow with a world's greatest stretch: step one foot forward, place both hands on the floor, then rotate one arm toward the ceiling. Hold three breaths and switch sides.

Finish with a seated shoulder pass-through: hold a towel or band wide and circle it slowly from your thighs to your lower back and return. Keep your ribs down and avoid forcing the range.

Do this routine daily. Consistency matters more than intensity. Stop if you feel sharp pain and consult a professional when needed.$body$, false, 'JourneyFitDaily Coaching Team', 3),
  ('How to Calculate Your BMI and What It Really Means', 'bmi-explained', 'Health Basics', 'BMI is a quick screening number, not a complete picture of your health. Here is how to use it well.',
$body$Body Mass Index, or BMI, compares your weight to your height. The formula is your weight in kilograms divided by the square of your height in metres.

For most adults, a BMI between 18.5 and 24.9 is treated as the healthy range. Below 18.5 is underweight, 25 to 29.9 is overweight, and 30 or above is obesity. These ranges are general guides and may not fit athletes, pregnant people, older adults or children.

BMI does not measure body fat directly. It also does not tell you where fat is stored or how much muscle you carry. A muscular person can have a high BMI and be very fit.

Use BMI together with waist measurement, progress photos, strength, stamina and how you feel. Track the trend over weeks, not day to day. Speak with a qualified health professional before making major changes to your weight.$body$, false, 'JourneyFitDaily Coaching Team', 4),
  ('Protein Made Simple: How Much Do You Need?', 'protein-made-simple', 'Nutrition', 'Protein supports muscle repair, recovery and healthy meals. Learn easy portion guides for everyday Indian food.',
$body$Protein is made of amino acids that help repair tissue, build muscle and keep you full between meals. Active adults often benefit from more protein than the basic minimum.

A practical daily guide for most healthy active people is 1.2 to 1.6 grams of protein per kilogram of body weight. A 65 kg person would aim for roughly 78 to 104 grams per day. Spread it across three or four meals.

You do not need imported supplements. One cup of dal gives about 9 grams of protein. One cup of paneer gives around 18 grams. Two eggs give about 12 grams. One cup of curd gives roughly 12 grams. Soya chunks, chana, rajma, milk and fish are also strong options.

Build every meal around a protein source, then add vegetables, a smart carb and some healthy fat. Protein powder is optional and should never replace whole meals.$body$, false, 'Sneha Iyer, Nutritionist', 4),
  ('Beginner Strength Training: Your First Four Weeks', 'beginner-strength-first-four-weeks', 'Workouts', 'A clear four-week roadmap to learn the basic lifts, build confidence and avoid common mistakes.',
$body$Your first month of strength training is about learning movements, not chasing heavy weights. Start with two or three full-body sessions each week, leaving at least one rest day between sessions.

Week one: learn the squat, push-up, row, hip hinge and plank using only bodyweight or very light weights. Do two sets of each and stop with two or three good reps still in reserve.

Week two: add one set to each exercise. Film one set from the side to check your squat depth and back position.

Week three: choose a weight you can lift with clean form for 10 to 12 reps. Increase slowly when all sets feel controlled.

Week four: repeat your best session and note your weights. Keep a simple log. Progress comes from doing the basics well for many weeks, not from soreness or complicated routines.$body$, false, 'Arun Kumar, Head Trainer', 5),
  ('The Science of Fat Loss Without Losing Muscle', 'fat-loss-without-losing-muscle', 'Weight Loss', 'A calm, evidence-based look at calorie balance, strength training and recovery for lasting fat loss.',
$body$Fat loss happens when you use more energy than you take in over time. But a very aggressive deficit can cost you muscle, energy and motivation.

Aim for a moderate deficit of roughly 300 to 500 calories per day. That is enough to lose around 0.25 to 0.5 kg per week for many people. Eat enough protein, around 1.6 to 2.0 grams per kilogram of body weight, to protect lean tissue.

Keep strength training two to four times per week. Your body keeps muscle when it is told the muscle is needed. Add walking and low-impact cardio to raise daily energy use without wrecking recovery.

Sleep seven to nine hours. Track your weekly average weight, waist and workout performance. If weight is not moving after three weeks, reduce portions slightly or add movement. If you feel exhausted, eat more and recover. Slow and steady wins.$body$, true, 'Sneha Iyer, Nutritionist', 6),
  ('Building a Sustainable Weekly Workout Schedule', 'sustainable-weekly-workout-schedule', 'Workouts', 'Stop starting over every Monday. Design a weekly plan that fits your real life and keeps you consistent.',
$body$The best workout plan is the one you can repeat on a busy week. Begin with the number of days you can truly protect: two, three or four.

A simple three-day structure: Monday strength, Wednesday cardio or sport, Saturday strength and mobility. Keep the same days for four weeks so the routine becomes automatic.

Make each session short enough to finish. Forty-five minutes including warm-up is plenty for most people. Prepare clothes and equipment the night before.

Use a minimum version for hard days. If you only have 15 minutes, do two rounds of a short circuit instead of skipping. A small session keeps the habit alive.

Review every four weeks. Change exercises only when progress stalls or you are bored. Boring consistency beats exciting chaos.$body$, false, 'JourneyFitDaily Coaching Team', 4),
  ('Nutrition for Muscle Gain: A Practical Plate Guide', 'nutrition-for-muscle-gain', 'Nutrition', 'Gaining muscle needs a small surplus, enough protein and repeatable meals. Use this plate guide to keep it simple.',
$body$Muscle growth needs three things: progressive strength training, enough protein and a small calorie surplus. Most people do well with 200 to 300 extra calories per day above maintenance.

Divide your plate into thirds. One third is a protein source such as eggs, paneer, chicken, fish, dal, rajma or curd. One third is a grain or starch such as rice, roti, oats or potato. The last third is vegetables and fruit for fibre and micronutrients.

Add a protein-rich snack between meals: Greek yogurt with nuts, roasted chana, a banana with peanut butter, or a milk-based smoothie. Around training, eat a normal meal with carbs and protein within a couple of hours.

Track your weight weekly. If it has not moved for three weeks, add one small snack. If you are gaining too much around the waist, reduce the snack. Forget perfection: hit your protein and train hard.$body$, true, 'Sneha Iyer, Nutritionist', 5),
  ('Recovery: The Missing Half of Your Fitness Plan', 'recovery-missing-half', 'Recovery', 'Sleep, hydration and easy days are not lazy habits. They are how your body turns workouts into results.',
$body$Training creates stress. Recovery is when your body adapts and becomes stronger. Without it, more training only adds fatigue.

Sleep is the strongest recovery tool. Most adults need seven to nine hours. A regular bedtime and a dark, cool room help more than any supplement.

Hydration matters too. Start the day with water, drink with meals and sip during workouts. Pale yellow urine is a simple everyday sign of good hydration.

Plan at least one full rest day each week and one easy week every six to eight weeks. Easy movement like walking, stretching or cycling can help sore muscles feel better.

If your resting heart rate is up, sleep is poor and workouts feel heavy for several days, take a deload. You will not lose progress in one easy week, and you will often come back stronger.$body$, true, 'Dr. Kavya Rao, Sports Physiotherapist', 4)
ON CONFLICT (slug) DO NOTHING;
