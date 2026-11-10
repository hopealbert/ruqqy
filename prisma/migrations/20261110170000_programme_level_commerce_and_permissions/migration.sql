-- Programme level above Course (module).
--
-- A programme is the sellable unit: one price, one checkout, one enrolment
-- opens every module inside it. This migration:
--   * creates the Programme table and the flagship "Go Backend Development"
--     programme, and assigns every existing module (course) to it;
--   * moves the price from Course to Programme (course prices were all 0,
--     and the Go programme starts at 0);
--   * converts Order.courseId to Order.programmeId, BACKFILLING each order
--     with its module's programme (rows whose module no longer exists are
--     deleted — none are expected; the app has never been deployed);
--   * converts DiscountCode.courseId to DiscountCode.programmeId the same way;
--   * converts StaffPermission.courseId to StaffPermission.programmeId the
--     same way (module-scoped grants become programme-scoped; duplicates
--     collapsing into one programme are de-duplicated).

-- 1. Programme table ---------------------------------------------------------
CREATE TABLE "Programme" (
    "id" TEXT NOT NULL,
    "slug" TEXT NOT NULL,
    "title" TEXT NOT NULL,
    "description" TEXT NOT NULL DEFAULT '',
    "price" DECIMAL(10,2) NOT NULL DEFAULT 0,
    "published" BOOLEAN NOT NULL DEFAULT true,
    "ordering" INTEGER NOT NULL DEFAULT 0,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP(3) NOT NULL,

    CONSTRAINT "Programme_pkey" PRIMARY KEY ("id")
);

CREATE UNIQUE INDEX "Programme_slug_key" ON "Programme"("slug");

-- 2. The flagship programme ---------------------------------------------------
INSERT INTO "Programme" ("id", "slug", "title", "description", "price", "published", "ordering", "createdAt", "updatedAt")
VALUES (
    'go-backend-development',
    'go-backend-development',
    'Go Backend Development',
    'The flagship programme: a complete six-month curriculum that takes experienced developers to production-ready Go backend engineering, across twelve modules from language fundamentals to observability and reliability.',
    0, true, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
)
ON CONFLICT ("slug") DO NOTHING;

-- 3. Course.programmeId (backfilled) + drop Course.price ----------------------
ALTER TABLE "Course" ADD COLUMN "programmeId" TEXT;

UPDATE "Course" SET "programmeId" = 'go-backend-development';

ALTER TABLE "Course" ALTER COLUMN "programmeId" SET NOT NULL;

ALTER TABLE "Course" ADD CONSTRAINT "Course_programmeId_fkey"
    FOREIGN KEY ("programmeId") REFERENCES "Programme"("id") ON DELETE RESTRICT ON UPDATE CASCADE;

ALTER TABLE "Course" DROP COLUMN "price";

-- 4. StaffPermission: courseId -> programmeId (backfilled via the module) -----
ALTER TABLE "StaffPermission" ADD COLUMN "programmeId" TEXT;

UPDATE "StaffPermission" sp
SET "programmeId" = c."programmeId"
FROM "Course" c
WHERE sp."courseId" = c."id";

-- Module-scoped grants in the same programme collapse to one row: de-duplicate.
DELETE FROM "StaffPermission" a
USING "StaffPermission" b
WHERE a."id" > b."id"
  AND a."userId" = b."userId"
  AND a."permission" = b."permission"
  AND a."programmeId" IS NOT DISTINCT FROM b."programmeId";

DROP INDEX "StaffPermission_userId_permission_courseId_key";
ALTER TABLE "StaffPermission" DROP CONSTRAINT "StaffPermission_courseId_fkey";
ALTER TABLE "StaffPermission" DROP COLUMN "courseId";

ALTER TABLE "StaffPermission" ADD CONSTRAINT "StaffPermission_programmeId_fkey"
    FOREIGN KEY ("programmeId") REFERENCES "Programme"("id") ON DELETE CASCADE ON UPDATE CASCADE;

CREATE UNIQUE INDEX "StaffPermission_userId_permission_programmeId_key"
    ON "StaffPermission"("userId", "permission", "programmeId");

-- 5. Order: courseId -> programmeId (backfilled via the module) ----------------
ALTER TABLE "Order" ADD COLUMN "programmeId" TEXT;

UPDATE "Order" o
SET "programmeId" = c."programmeId"
FROM "Course" c
WHERE o."courseId" = c."id";

-- An order whose module no longer exists cannot be attributed to a programme.
DELETE FROM "Order" WHERE "programmeId" IS NULL;

ALTER TABLE "Order" ALTER COLUMN "programmeId" SET NOT NULL;

DROP INDEX "Order_userId_courseId_idx";
ALTER TABLE "Order" DROP CONSTRAINT "Order_courseId_fkey";
ALTER TABLE "Order" DROP COLUMN "courseId";

ALTER TABLE "Order" ADD CONSTRAINT "Order_programmeId_fkey"
    FOREIGN KEY ("programmeId") REFERENCES "Programme"("id") ON DELETE CASCADE ON UPDATE CASCADE;

CREATE INDEX "Order_userId_programmeId_idx" ON "Order"("userId", "programmeId");

-- 6. DiscountCode: courseId -> programmeId (backfilled via the module) ----------
ALTER TABLE "DiscountCode" ADD COLUMN "programmeId" TEXT;

UPDATE "DiscountCode" d
SET "programmeId" = c."programmeId"
FROM "Course" c
WHERE d."courseId" = c."id";

ALTER TABLE "DiscountCode" DROP CONSTRAINT "DiscountCode_courseId_fkey";
ALTER TABLE "DiscountCode" DROP COLUMN "courseId";

ALTER TABLE "DiscountCode" ADD CONSTRAINT "DiscountCode_programmeId_fkey"
    FOREIGN KEY ("programmeId") REFERENCES "Programme"("id") ON DELETE SET NULL ON UPDATE CASCADE;
