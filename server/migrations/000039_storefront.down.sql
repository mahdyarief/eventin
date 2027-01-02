DROP TABLE IF EXISTS storefront_state;
DROP TABLE IF EXISTS storefront_revisions;
DELETE FROM permissions WHERE key IN ('storefront.edit', 'storefront.publish');
