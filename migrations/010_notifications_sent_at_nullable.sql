-- Migration 010: notifications.sent_at nullable — set on successful send only
--
-- Before: sent_at NOT NULL DEFAULT now() — claim INSERT auto-stamped sent_at
-- even when the email send failed later in the same transaction. The stale
-- check (D.4.4 Opsi B) on retry then saw a non-NULL sent_at on a pending row
-- and skipped it, permanently dropping the email.
--
-- After: sent_at is NULL after claim; worker sets it to now() only after
-- mailer.Send succeeds inside the same WithTxOnce.

ALTER TABLE notifications
    ALTER COLUMN sent_at DROP NOT NULL,
    ALTER COLUMN sent_at DROP DEFAULT;

-- Existing rows already have a valid sent_at; backfill any NULLs from
-- before this migration (safety net for rows in-flight during deploy).
UPDATE notifications SET sent_at = now() WHERE sent_at IS NULL;
