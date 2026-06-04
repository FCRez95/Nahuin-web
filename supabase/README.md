# Supabase Schema

Database changes live in `supabase/migrations`.

## Apply Without CLI

Open the Supabase project dashboard, go to SQL Editor, and run the migration SQL.

## Apply With CLI

Install the Supabase CLI, then from the repo root:

```sh
supabase login
supabase link
supabase db push
```

Use the São Paulo project when linking.
