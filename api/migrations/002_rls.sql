-- JourneyFitDaily - Row Level Security (RLS) tenant isolation
-- The API application role (journeyfit_app) is subject to these policies.
-- Every API transaction sets:
--   app.user_id          authenticated user uuid
--   app.tenant_id        current tenant (gym) uuid, or empty
--   app.tenant_staff     'on' when the user is staff of the current tenant
--   app.platform_admin   'on' for platform administrators
-- Platform admin operations and public/auth lookups use a separate superuser pool.

CREATE OR REPLACE FUNCTION platform.current_user_id() RETURNS uuid
LANGUAGE sql STABLE AS $$
  SELECT NULLIF(current_setting('app.user_id', true), '')::uuid
$$;

CREATE OR REPLACE FUNCTION platform.current_tenant_id() RETURNS uuid
LANGUAGE sql STABLE AS $$
  SELECT NULLIF(current_setting('app.tenant_id', true), '')::uuid
$$;

CREATE OR REPLACE FUNCTION platform.is_platform_admin() RETURNS boolean
LANGUAGE sql STABLE AS $$
  SELECT COALESCE(current_setting('app.platform_admin', true), 'off') = 'on'
$$;

CREATE OR REPLACE FUNCTION platform.is_tenant_staff() RETURNS boolean
LANGUAGE sql STABLE AS $$
  SELECT COALESCE(current_setting('app.tenant_staff', true), 'off') = 'on'
$$;

CREATE OR REPLACE FUNCTION platform.user_in_current_tenant(uid uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = platform, pg_catalog AS $$
  SELECT EXISTS (
    SELECT 1 FROM platform.user_roles ur
    WHERE ur.user_id = uid AND ur.tenant_id = platform.current_tenant_id()
  ) OR EXISTS (
    SELECT 1 FROM platform.tenant_memberships tm
    WHERE tm.user_id = uid AND tm.tenant_id = platform.current_tenant_id() AND tm.status = 'active'
  )
$$;

CREATE OR REPLACE FUNCTION fitness.client_belongs_to_current_user(cid uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = fitness, platform, pg_catalog AS $$
  SELECT EXISTS (
    SELECT 1 FROM fitness.clients c
    WHERE c.id = cid AND c.user_id = platform.current_user_id() AND c.deleted_at IS NULL
  )
$$;

CREATE OR REPLACE FUNCTION fitness.profile_visible(uid uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = fitness, platform, pg_catalog AS $$
  SELECT platform.is_platform_admin()
    OR uid = platform.current_user_id()
    OR (platform.is_tenant_staff() AND EXISTS (
      SELECT 1 FROM fitness.clients c
      WHERE c.user_id = uid AND c.tenant_id = platform.current_tenant_id() AND c.deleted_at IS NULL
    ))
$$;

CREATE OR REPLACE FUNCTION fitness.plan_is_editable(pid uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = fitness, platform, pg_catalog AS $$
  SELECT platform.is_platform_admin() OR EXISTS (
    SELECT 1 FROM fitness.workout_plans p
    WHERE p.id = pid AND p.deleted_at IS NULL AND (
      (p.tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff())
      OR p.owner_user_id = platform.current_user_id()
    )
  )
$$;

CREATE OR REPLACE FUNCTION fitness.plan_is_accessible(pid uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = fitness, platform, pg_catalog AS $$
  SELECT platform.is_platform_admin() OR fitness.plan_is_editable(pid) OR EXISTS (
    SELECT 1 FROM fitness.workout_plans p
    WHERE p.id = pid AND p.deleted_at IS NULL AND (
      p.is_global = true
      OR EXISTS (
        SELECT 1 FROM fitness.client_workout_plans cwp
        JOIN fitness.clients c ON c.id = cwp.client_id
        WHERE cwp.plan_id = p.id AND c.user_id = platform.current_user_id() AND c.deleted_at IS NULL
      )
    )
  )
$$;

CREATE OR REPLACE FUNCTION fitness.plan_day_is_editable(did uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = fitness, platform, pg_catalog AS $$
  SELECT EXISTS (SELECT 1 FROM fitness.workout_plan_days d WHERE d.id = did AND fitness.plan_is_editable(d.plan_id))
$$;

CREATE OR REPLACE FUNCTION fitness.plan_day_is_accessible(did uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = fitness, platform, pg_catalog AS $$
  SELECT EXISTS (SELECT 1 FROM fitness.workout_plan_days d WHERE d.id = did AND fitness.plan_is_accessible(d.plan_id))
$$;

CREATE OR REPLACE FUNCTION fitness.diet_plan_is_editable(pid uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = fitness, platform, pg_catalog AS $$
  SELECT platform.is_platform_admin() OR EXISTS (
    SELECT 1 FROM fitness.diet_plans p
    WHERE p.id = pid AND p.deleted_at IS NULL AND (
      (p.tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff())
      OR p.owner_user_id = platform.current_user_id()
    )
  )
$$;

CREATE OR REPLACE FUNCTION fitness.diet_plan_is_accessible(pid uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = fitness, platform, pg_catalog AS $$
  SELECT platform.is_platform_admin() OR fitness.diet_plan_is_editable(pid) OR EXISTS (
    SELECT 1 FROM fitness.diet_plans p
    WHERE p.id = pid AND p.deleted_at IS NULL AND (
      p.is_global = true
      OR EXISTS (
        SELECT 1 FROM fitness.client_diet_plans cdp
        JOIN fitness.clients c ON c.id = cdp.client_id
        WHERE cdp.plan_id = p.id AND c.user_id = platform.current_user_id() AND c.deleted_at IS NULL
      )
    )
  )
$$;

CREATE OR REPLACE FUNCTION fitness.active_individual_premium(uid uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = platform, pg_catalog AS $$
  SELECT EXISTS (
    SELECT 1 FROM platform.subscriptions s
    JOIN platform.plans p ON p.id = s.plan_id
    WHERE s.user_id = uid AND s.audience = 'individual'
      AND s.status IN ('active','trialing') AND s.current_period_end > now()
      AND p.code <> 'individual_free'
  )
$$;

GRANT EXECUTE ON FUNCTION platform.current_user_id() TO journeyfit_app;
GRANT EXECUTE ON FUNCTION platform.current_tenant_id() TO journeyfit_app;
GRANT EXECUTE ON FUNCTION platform.is_platform_admin() TO journeyfit_app;
GRANT EXECUTE ON FUNCTION platform.is_tenant_staff() TO journeyfit_app;
GRANT EXECUTE ON FUNCTION platform.user_in_current_tenant(uuid) TO journeyfit_app;
GRANT EXECUTE ON FUNCTION fitness.client_belongs_to_current_user(uuid) TO journeyfit_app;
GRANT EXECUTE ON FUNCTION fitness.profile_visible(uuid) TO journeyfit_app;
GRANT EXECUTE ON FUNCTION fitness.plan_is_editable(uuid) TO journeyfit_app;
GRANT EXECUTE ON FUNCTION fitness.plan_is_accessible(uuid) TO journeyfit_app;
GRANT EXECUTE ON FUNCTION fitness.plan_day_is_editable(uuid) TO journeyfit_app;
GRANT EXECUTE ON FUNCTION fitness.plan_day_is_accessible(uuid) TO journeyfit_app;
GRANT EXECUTE ON FUNCTION fitness.diet_plan_is_editable(uuid) TO journeyfit_app;
GRANT EXECUTE ON FUNCTION fitness.diet_plan_is_accessible(uuid) TO journeyfit_app;
GRANT EXECUTE ON FUNCTION fitness.active_individual_premium(uuid) TO journeyfit_app;

-- Enable + force RLS on every table
DO $$
DECLARE t text;
BEGIN
  FOR t IN
    SELECT format('%I.%I', schemaname, tablename) FROM pg_tables WHERE schemaname IN ('platform','fitness')
  LOOP
    EXECUTE format('ALTER TABLE %s ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %s FORCE ROW LEVEL SECURITY', t);
  END LOOP;
END $$;

-- ---------- shared catalog tables ----------
CREATE POLICY catalog_read ON platform.products FOR SELECT USING (true);
CREATE POLICY catalog_admin ON platform.products FOR ALL USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

CREATE POLICY plans_read ON platform.plans FOR SELECT USING (true);
CREATE POLICY plans_admin ON platform.plans FOR ALL USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

CREATE POLICY roles_read ON platform.roles FOR SELECT USING (true);
CREATE POLICY permissions_read ON platform.permissions FOR SELECT USING (true);
CREATE POLICY role_permissions_read ON platform.role_permissions FOR SELECT USING (true);
CREATE POLICY flags_read ON platform.feature_flags FOR SELECT USING (true);
CREATE POLICY flags_admin ON platform.feature_flags FOR ALL USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

-- ---------- tenants ----------
CREATE POLICY tenants_select ON platform.tenants FOR SELECT
  USING (platform.is_platform_admin() OR id = platform.current_tenant_id());
CREATE POLICY tenants_update ON platform.tenants FOR UPDATE
  USING (platform.is_platform_admin() OR (id = platform.current_tenant_id() AND platform.is_tenant_staff()))
  WITH CHECK (platform.is_platform_admin() OR (id = platform.current_tenant_id() AND platform.is_tenant_staff()));
CREATE POLICY tenants_admin ON platform.tenants FOR ALL
  USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

CREATE POLICY branding_select ON platform.branding_settings FOR SELECT
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND (platform.is_tenant_staff() OR platform.current_user_id() IS NOT NULL)));
CREATE POLICY branding_write ON platform.branding_settings FOR ALL
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()))
  WITH CHECK (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()));

CREATE POLICY domains_select ON platform.tenant_domains FOR SELECT
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()));
CREATE POLICY domains_write ON platform.tenant_domains FOR ALL
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()))
  WITH CHECK (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()));

-- ---------- users and roles ----------
CREATE POLICY users_select ON platform.users FOR SELECT
  USING (platform.is_platform_admin() OR id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND platform.user_in_current_tenant(id)));
CREATE POLICY users_update ON platform.users FOR UPDATE
  USING (platform.is_platform_admin() OR id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND platform.user_in_current_tenant(id)))
  WITH CHECK (platform.is_platform_admin() OR id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND platform.user_in_current_tenant(id)));
CREATE POLICY users_admin ON platform.users FOR ALL
  USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

CREATE POLICY user_roles_select ON platform.user_roles FOR SELECT
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY user_roles_admin ON platform.user_roles FOR ALL
  USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

CREATE POLICY tenant_memberships_select ON platform.tenant_memberships FOR SELECT
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY tenant_memberships_admin ON platform.tenant_memberships FOR ALL
  USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

-- ---------- billing ----------
CREATE POLICY subscriptions_select ON platform.subscriptions FOR SELECT
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY subscriptions_insert ON platform.subscriptions FOR INSERT
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY subscriptions_update ON platform.subscriptions FOR UPDATE
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY invoices_select ON platform.invoices FOR SELECT
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY invoices_insert ON platform.invoices FOR INSERT
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY invoices_update ON platform.invoices FOR UPDATE
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY payments_select ON platform.payments FOR SELECT
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY payments_insert ON platform.payments FOR INSERT
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY payments_update ON platform.payments FOR UPDATE
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

-- ---------- audit + notifications ----------
CREATE POLICY audit_select ON platform.audit_logs FOR SELECT
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY audit_admin ON platform.audit_logs FOR ALL
  USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

CREATE POLICY notifications_select ON platform.notifications FOR SELECT
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY notifications_update ON platform.notifications FOR UPDATE
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id())
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id());
CREATE POLICY notifications_admin ON platform.notifications FOR ALL
  USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

CREATE POLICY support_select ON platform.support_tickets FOR SELECT
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY support_insert ON platform.support_tickets FOR INSERT
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id());
CREATE POLICY support_update ON platform.support_tickets FOR UPDATE
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

-- ---------- gym catalog ----------
CREATE POLICY branches_select ON fitness.branches FOR SELECT
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND (platform.is_tenant_staff() OR platform.current_user_id() IS NOT NULL)));
CREATE POLICY branches_staff ON fitness.branches FOR ALL
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()))
  WITH CHECK (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()));

CREATE POLICY trainers_select ON fitness.trainers FOR SELECT
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND (platform.is_tenant_staff() OR platform.current_user_id() IS NOT NULL)));
CREATE POLICY trainers_staff ON fitness.trainers FOR ALL
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()))
  WITH CHECK (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()));

CREATE POLICY membership_plans_select ON fitness.membership_plans FOR SELECT
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND (platform.is_tenant_staff() OR platform.current_user_id() IS NOT NULL)));
CREATE POLICY membership_plans_staff ON fitness.membership_plans FOR ALL
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()))
  WITH CHECK (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()));

CREATE POLICY offers_select ON fitness.offers FOR SELECT
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND (platform.is_tenant_staff() OR platform.current_user_id() IS NOT NULL)));
CREATE POLICY offers_staff ON fitness.offers FOR ALL
  USING (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()))
  WITH CHECK (platform.is_platform_admin() OR (tenant_id = platform.current_tenant_id() AND platform.is_tenant_staff()));

-- ---------- clients + memberships ----------
CREATE POLICY clients_select ON fitness.clients FOR SELECT
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()) OR user_id = platform.current_user_id());
CREATE POLICY clients_staff ON fitness.clients FOR ALL
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY client_memberships_select ON fitness.client_memberships FOR SELECT
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()) OR fitness.client_belongs_to_current_user(client_id));
CREATE POLICY client_memberships_staff ON fitness.client_memberships FOR ALL
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

-- ---------- profiles + member-owned health data ----------
CREATE POLICY profiles_access ON fitness.profiles FOR ALL
  USING (fitness.profile_visible(user_id)) WITH CHECK (fitness.profile_visible(user_id));

CREATE POLICY measurements_access ON fitness.measurements FOR ALL
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY goals_access ON fitness.goals FOR ALL
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY activity_access ON fitness.activity_logs FOR ALL
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY hydration_access ON fitness.hydration_logs FOR ALL
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY nutrition_logs_access ON fitness.nutrition_logs FOR ALL
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY assessments_access ON fitness.fitness_assessments FOR ALL
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

-- ---------- attendance ----------
CREATE POLICY attendance_staff ON fitness.attendance FOR ALL
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY attendance_client_select ON fitness.attendance FOR SELECT
  USING (fitness.client_belongs_to_current_user(client_id));
CREATE POLICY attendance_client_insert ON fitness.attendance FOR INSERT
  WITH CHECK (fitness.client_belongs_to_current_user(client_id) AND tenant_id = platform.current_tenant_id());

-- ---------- exercises ----------
CREATE POLICY exercises_select ON fitness.exercises FOR SELECT
  USING (platform.is_platform_admin() OR is_global = true OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY exercises_staff ON fitness.exercises FOR ALL
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id() AND is_global = false))
  WITH CHECK (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id() AND is_global = false));

-- ---------- workout plans ----------
CREATE POLICY workout_plans_select ON fitness.workout_plans FOR SELECT
  USING (fitness.plan_is_accessible(id));
CREATE POLICY workout_plans_insert ON fitness.workout_plans FOR INSERT
  WITH CHECK (platform.is_platform_admin()
    OR (owner_user_id = platform.current_user_id() AND tenant_id IS NULL AND is_global = false)
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id() AND is_global = false));
CREATE POLICY workout_plans_update ON fitness.workout_plans FOR UPDATE
  USING (fitness.plan_is_editable(id)) WITH CHECK (fitness.plan_is_editable(id));
CREATE POLICY workout_plans_delete ON fitness.workout_plans FOR DELETE
  USING (fitness.plan_is_editable(id));

CREATE POLICY workout_plan_days_select ON fitness.workout_plan_days FOR SELECT
  USING (fitness.plan_is_accessible(plan_id));
CREATE POLICY workout_plan_days_insert ON fitness.workout_plan_days FOR INSERT
  WITH CHECK (fitness.plan_is_editable(plan_id));
CREATE POLICY workout_plan_days_update ON fitness.workout_plan_days FOR UPDATE
  USING (fitness.plan_is_editable(plan_id)) WITH CHECK (fitness.plan_is_editable(plan_id));
CREATE POLICY workout_plan_days_delete ON fitness.workout_plan_days FOR DELETE
  USING (fitness.plan_is_editable(plan_id));

CREATE POLICY workout_plan_exercises_select ON fitness.workout_plan_exercises FOR SELECT
  USING (fitness.plan_day_is_accessible(day_id));
CREATE POLICY workout_plan_exercises_insert ON fitness.workout_plan_exercises FOR INSERT
  WITH CHECK (fitness.plan_day_is_editable(day_id));
CREATE POLICY workout_plan_exercises_update ON fitness.workout_plan_exercises FOR UPDATE
  USING (fitness.plan_day_is_editable(day_id)) WITH CHECK (fitness.plan_day_is_editable(day_id));
CREATE POLICY workout_plan_exercises_delete ON fitness.workout_plan_exercises FOR DELETE
  USING (fitness.plan_day_is_editable(day_id));

CREATE POLICY client_workout_plans_select ON fitness.client_workout_plans FOR SELECT
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()) OR fitness.client_belongs_to_current_user(client_id));
CREATE POLICY client_workout_plans_staff ON fitness.client_workout_plans FOR ALL
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY workout_logs_access ON fitness.workout_logs FOR ALL
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

-- ---------- diet plans ----------
CREATE POLICY diet_plans_select ON fitness.diet_plans FOR SELECT
  USING (fitness.diet_plan_is_accessible(id));
CREATE POLICY diet_plans_insert ON fitness.diet_plans FOR INSERT
  WITH CHECK (platform.is_platform_admin()
    OR (owner_user_id = platform.current_user_id() AND tenant_id IS NULL AND is_global = false)
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id() AND is_global = false));
CREATE POLICY diet_plans_update ON fitness.diet_plans FOR UPDATE
  USING (fitness.diet_plan_is_editable(id)) WITH CHECK (fitness.diet_plan_is_editable(id));
CREATE POLICY diet_plans_delete ON fitness.diet_plans FOR DELETE
  USING (fitness.diet_plan_is_editable(id));

CREATE POLICY diet_plan_meals_select ON fitness.diet_plan_meals FOR SELECT
  USING (fitness.diet_plan_is_accessible(diet_plan_id));
CREATE POLICY diet_plan_meals_insert ON fitness.diet_plan_meals FOR INSERT
  WITH CHECK (fitness.diet_plan_is_editable(diet_plan_id));
CREATE POLICY diet_plan_meals_update ON fitness.diet_plan_meals FOR UPDATE
  USING (fitness.diet_plan_is_editable(diet_plan_id)) WITH CHECK (fitness.diet_plan_is_editable(diet_plan_id));
CREATE POLICY diet_plan_meals_delete ON fitness.diet_plan_meals FOR DELETE
  USING (fitness.diet_plan_is_editable(diet_plan_id));

CREATE POLICY client_diet_plans_select ON fitness.client_diet_plans FOR SELECT
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()) OR fitness.client_belongs_to_current_user(client_id));
CREATE POLICY client_diet_plans_staff ON fitness.client_diet_plans FOR ALL
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

-- ---------- messages + announcements ----------
CREATE POLICY messages_select ON fitness.messages FOR SELECT
  USING (platform.is_platform_admin() OR from_user_id = platform.current_user_id() OR to_user_id = platform.current_user_id()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY messages_insert ON fitness.messages FOR INSERT
  WITH CHECK (platform.is_platform_admin()
    OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id())
    OR (from_user_id = platform.current_user_id() AND tenant_id = platform.current_tenant_id() AND fitness.client_belongs_to_current_user(client_id)));
CREATE POLICY messages_update ON fitness.messages FOR UPDATE
  USING (platform.is_platform_admin() OR to_user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR to_user_id = platform.current_user_id() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY announcements_staff ON fitness.announcements FOR ALL
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

-- ---------- content ----------
CREATE POLICY content_select ON fitness.content_articles FOR SELECT
  USING (is_published = true OR platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));
CREATE POLICY content_staff ON fitness.content_articles FOR ALL
  USING (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()))
  WITH CHECK (platform.is_platform_admin() OR (platform.is_tenant_staff() AND tenant_id = platform.current_tenant_id()));

CREATE POLICY user_preferences_access ON fitness.user_preferences FOR ALL
  USING (platform.is_platform_admin() OR user_id = platform.current_user_id())
  WITH CHECK (platform.is_platform_admin() OR user_id = platform.current_user_id());
