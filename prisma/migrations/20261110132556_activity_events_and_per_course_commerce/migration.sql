/*
  Warnings:

  - Added the required column `courseId` to the `Order` table without a default value. This is not possible if the table is not empty.

*/
-- AlterTable
ALTER TABLE "Course" ADD COLUMN     "price" DECIMAL(10,2) NOT NULL DEFAULT 0;

-- Per-course pricing replaces the old single global price setting: existing
-- courses inherit the old global value, then the setting is removed.
-- (Currency stays as the "programme_currency" setting.)
UPDATE "Course" SET "price" = (SELECT CAST("value" AS DECIMAL(10,2)) FROM "Setting" WHERE "key" = 'programme_price')
WHERE EXISTS (SELECT 1 FROM "Setting" WHERE "key" = 'programme_price' AND "value" ~ '^[0-9]+(\.[0-9]+)?$');
DELETE FROM "Setting" WHERE "key" = 'programme_price';

-- AlterTable
ALTER TABLE "DiscountCode" ADD COLUMN     "courseId" TEXT;

-- Orders are now per course. The app has never been deployed, so the only
-- rows that can exist are sandbox test orders; they are discarded so the
-- required courseId can be added.
DELETE FROM "Order";

-- AlterTable
ALTER TABLE "Order" ADD COLUMN     "courseId" TEXT NOT NULL;

-- CreateTable
CREATE TABLE "ActivityEvent" (
    "id" TEXT NOT NULL,
    "userId" TEXT,
    "type" TEXT NOT NULL,
    "metadata" JSONB,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "ActivityEvent_pkey" PRIMARY KEY ("id")
);

-- CreateIndex
CREATE INDEX "ActivityEvent_userId_createdAt_idx" ON "ActivityEvent"("userId", "createdAt");

-- CreateIndex
CREATE INDEX "ActivityEvent_type_idx" ON "ActivityEvent"("type");

-- CreateIndex
CREATE INDEX "Order_userId_courseId_idx" ON "Order"("userId", "courseId");

-- AddForeignKey
ALTER TABLE "ActivityEvent" ADD CONSTRAINT "ActivityEvent_userId_fkey" FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "DiscountCode" ADD CONSTRAINT "DiscountCode_courseId_fkey" FOREIGN KEY ("courseId") REFERENCES "Course"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "Order" ADD CONSTRAINT "Order_courseId_fkey" FOREIGN KEY ("courseId") REFERENCES "Course"("id") ON DELETE CASCADE ON UPDATE CASCADE;
