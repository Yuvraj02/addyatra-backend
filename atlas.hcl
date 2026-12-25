# Atlas configuration for AddYatra modular migrations.
#
# Each module owns internal/modules/{module}/migrations and stores its revision
# history inside that module's PostgreSQL schema (--revisions-schema).
# scripts/migrate.sh applies modules in dependency order.
#
# Usage examples:
#   atlas migrate hash --dir file://internal/modules/users/migrations
#   atlas migrate apply --env users
#   atlas migrate status --env users

env "local" {
  url = getenv("DATABASE_URL")
  dev = getenv("DEV_DATABASE_URL")
}

env "users" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/users/migrations"
    revisions_schema = "users"
  }
}

env "auth" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/auth/migrations"
    revisions_schema = "auth"
  }
}

env "businesses" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/businesses/migrations"
    revisions_schema = "businesses"
  }
}

env "vehicles" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/vehicles/migrations"
    revisions_schema = "vehicles"
  }
}

env "drivers" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/drivers/migrations"
    revisions_schema = "drivers"
  }
}

env "routes" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/routes/migrations"
    revisions_schema = "routes"
  }
}

env "advertisements" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/advertisements/migrations"
    revisions_schema = "advertisements"
  }
}

env "bookings" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/bookings/migrations"
    revisions_schema = "bookings"
  }
}

env "payments" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/payments/migrations"
    revisions_schema = "payments"
  }
}

env "analytics" {
  url = getenv("DATABASE_URL")
  migration {
    dir = "file://internal/modules/analytics/migrations"
    revisions_schema = "analytics"
  }
}

lint {
  destructive {
    error = true
  }
}
