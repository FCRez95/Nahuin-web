create policy "Players can create their own characters"
on public.characters
for insert
to authenticated
with check ((select auth.uid()) = account_id);

create policy "Players can delete their own characters"
on public.characters
for delete
to authenticated
using ((select auth.uid()) = account_id);
