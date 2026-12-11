package database // import "admin-console/internal/database"
import "database/sql"

var schemaVersion = len(migrations)

// Order is important. Add new migrations at the end of the list.
var migrations = [...]func(tx *sql.Tx) error{
	func(tx *sql.Tx) (err error) {
		sql := `
			CREATE TABLE sys_schema_version (
				version text not null
			);

			CREATE TABLE sys_users (
				id SERIAL,
				user_id bigint not null unique,
				username text not null unique,
				nickname text,
				email text,
				phonenumber text,
				password text,
				is_admin bool default 'f',
				last_login_at timestamp with time zone,
				remark text,
				primary key (id)
			);
			
			CREATE INDEX sys_users_user_id_idx
				ON sys_users (user_id);
			
			CREATE INDEX sys_users_username_idex
				ON sys_users (username);
		`
		_, err = tx.Exec(sql)
		return err
	},
	func(tx *sql.Tx) (err error) {
		_, err = tx.Exec(`
			CREATE TABLE sys_web_sessions (
				id text not null,
				secret_hash bytea not null,
				user_id bigint references sys_users(user_id) on delete cascade,
				created_at timestamp with time zone not null default now(),
				user_agent text not null default '',
				ip inet,
				state jsonb not null default '{}'::jsonb,
				primary key (id),
				check (jsonb_typeof(state) = 'object')
			);

			CREATE INDEX sys_web_sessions_user_id_idx
				ON sys_web_sessions (user_id)
				WHERE user_id IS NOT NULL;

			CREATE INDEX sys_web_sessions_created_at_idx
				ON sys_web_sessions (created_at);
		`)
		return err
	},
	func(tx *sql.Tx) (err error) {
		_, err = tx.Exec(`
			CREATE TABLE sys_login_info (
				info_id SERIAL,
				user_id bigint,
				username text not null,
				ip inet,
				login_location text,
				browser text,
				os text,
				status varchar(1) not null,
				message text,
				login_at timestamp with time zone not null,
				primary key (info_id)
			);
			
			CREATE INDEX sys_login_info_user_id_idx
				ON sys_login_info (user_id);
			
			CREATE INDEX sys_login_info_username_idx
				ON sys_login_info (username);
			
			CREATE INDEX sys_login_info_login_at_idx
				ON sys_login_info (login_at);
		`)
		return err
	},
	func(tx *sql.Tx) (err error) {
		_, err = tx.Exec(`
			CREATE TABLE sys_menu (
				id SERIAL,
				menu_id bigint not null unique,
				menu_name text not null unique,
				parent_id bigint not null default 0,
				order_num int,
				path text,
				component text,
				query text,
				route_name text,
				is_frame bool not null default 't',
				is_cache bool not null default 'f',
				menu_type varchar(1),
				visible varchar(1),
				status varchar(1),
				perms text,
				icon text,
				create_by text not null,
				create_at timestamp with time zone not null,
				update_by text,
				update_at timestamp with time zone,
				remark text,
				primary key(id)
			);

			CREATE INDEX sys_menu_menu_id_idx
				ON sys_menu (menu_id);
			
			CREATE INDEX sys_menu_parent_id_idx
				ON sys_menu (parent_id);
			
			CREATE INDEX sys_menu_perms_idx
				ON sys_menu (perms);
		`)
		return err
	},
	// func(tx *sql.Tx) (err error) {
	// 	_, err = tx.Exec(`
	// 		CREATE TABLE sys_departments (
	// 			id SERIAL,
	// 			dept_id bigint not null unique,
	// 			parent_id bigint,
	// 			ancestors text,
	// 			dept_name text,
	// 			order_num int,
	// 			leader text,
	// 			phone text,
	// 			email text,
	// 			status varchar(1) default "0",
	// 			del_flag bool default false,
	// 			create_by text,
	// 			create_time timestamp with timezone not null,
	// 			update_by text,
	// 			update_time timestamp with timezone,
	// 			primary key(id)
	// 		);

	// 		CREATE INDEX sys_departments_parent_id_idx
	// 			ON sys_departments (parent_id);

	// 		CREATE INDEX sys_departments_dept_id_idx
	// 			ON sys_departments (dept_id);

	// 	`)
	// 	return err
	// },
	//Content which AI Generated.
	func(tx *sql.Tx) (err error) {
		_, err = tx.Exec(`
			CREATE TABLE sys_departments (
				id serial NOT NULL PRIMARY KEY,
				dept_id bigint NOT NULL UNIQUE,
				parent_id bigint NULL DEFAULT 0,
				ancestors text NULL DEFAULT '',
				dept_name text NULL DEFAULT '',
				order_num integer NULL DEFAULT 0,
				leader text NULL DEFAULT NULL,
				phone text NULL DEFAULT NULL,
				email text NULL DEFAULT NULL,
				status text NULL DEFAULT '0',
				del_flag boolean NULL DEFAULT FALSE,
				create_by text NOT NULL DEFAULT '',
				create_time timestamp(0) with time zone NOT NULL,
				update_by text NULL DEFAULT '',
				update_time timestamp(0) with time zone NULL DEFAULT NULL
			);

			CREATE INDEX sys_departments_parent_id_idx
				ON sys_departments (parent_id);
			
			CREATE INDEX sys_departments_dept_id_idx
				ON sys_departments (dept_id);
		`)
		return err
	},
	func(tx *sql.Tx) (err error) {
		_, err = tx.Exec(`
			ALTER TABLE sys_users
				ADD COLUMN dept_id bigint,
				ADD COLUMN user_type text default '00',
				ADD COLUMN sex varchar(1) default '0',
				ADD COLUMN avatar text,
				ADD COLUMN status varchar(1) default '0',
				ADD COLUMN del_flag boolean NULL DEFAULT FALSE;
		`)
		return err
	},
	func(tx *sql.Tx) (err error) {
		_, err = tx.Exec(`
			CREATE TABLE sys_roles (
				id serial NOT NULL PRIMARY KEY,
				role_id bigint NOT NULL UNIQUE,
				role_name text NOT NULL,
				role_key text NOT NULL,
				role_sort integer NOT NULL,
				data_scope text NULL DEFAULT '1',
				menu_check_strictly boolean NULL DEFAULT TRUE,
				dept_check_strictly boolean NULL DEFAULT TRUE,
				status text NOT NULL,
				del_flag boolean NULL DEFAULT FALSE,
				create_by text NOT NULL DEFAULT '',
				create_time timestamp with time zone NOT NULL,
				update_by text NULL DEFAULT '',
				update_time timestamp with time zone NULL DEFAULT NULL,
				remark text NULL DEFAULT NULL
				);
			CREATE UNIQUE INDEX sys_roles_role_name_idx
				ON sys_roles USING btree (role_name ASC);
		`)
		return err
	},
	// Generated on 2026-12-11 for model Post.
	func(tx *sql.Tx) (err error) {
		_, err = tx.Exec(`
			CREATE TABLE "sys_posts" (
				"id" serial NOT NULL,
				"post_id" bigint NOT NULL,
				"post_code" text NOT NULL,
				"post_name" text NOT NULL,
				"post_sort" integer NOT NULL,
				"status" text NOT NULL,
				"create_by" text NOT NULL DEFAULT '',
				"create_time" timestamp(0) with time zone NOT NULL,
				"update_by" text NULL DEFAULT '',
				"update_time" timestamp(0) with time zone NULL DEFAULT NULL,
				"remark" text NULL DEFAULT NULL,
				CONSTRAINT "sys_posts_pkey" PRIMARY KEY ("id"),
				CONSTRAINT "sys_posts_post_id_key" UNIQUE ("post_id")
			);

			CREATE INDEX "sys_posts_post_code_idx"
				ON "sys_posts" USING btree ("post_code" ASC);

			CREATE INDEX "sys_posts_post_name_idx"
				ON "sys_posts" USING btree ("post_name" ASC);
			`)
		return err
	},
}
