// Define an environment named "local"
env "local" {
  // Declare where the schema definition resides.
  // Each table and enum type is defined in its own file under spec/database.
  src = "file://spec/database/main.sql"

  // Define the URL of the database which is managed
  // in this environment.
  url = "postgres://postgres:postgres@localhost:5432/postgres?search_path=public&sslmode=disable"

  // Define the URL of the Dev Database for this environment
  // See: https://atlasgo.io/concepts/dev-database
  dev = "postgres://postgres:postgres@localhost:5432/dev?search_path=public&sslmode=disable"

  migration {
    dir    = "file://database/migrations"
    format = "golang-migrate"
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
    schema{
        inspect = "{{ sql . | split | write \"spec/database\" }}"    
    }
  }
}
