# OVHcloud bucket

1. In the OVHcloud control panel, create an S3-compatible Object Storage **bucket**. Note its name and region.
2. Create an **S3 user dedicated** to Blobgate, different from the owner of the bucket. OVHcloud does not apply the implicit deny to the owner, so the policy would not limit its permissions.
3. Import the policy [deploy/ovh-policy.json](../deploy/ovh-policy.json) for that user, replacing `YOUR-BUCKET-NAME` with the bucket name in both places. It allows listing, reading, writing and deleting only in that bucket.
4. In Blobgate, go to **Buckets**, click **Register bucket** and fill in:

| Field | Value |
|---|---|
| Provider | OVHcloud |
| Region | In lowercase: `gra`, `sbg`, `bhs`... |
| Bucket | The exact name |
| Access key and Secret key | Those of the S3 user |

5. Click **Test connection**. It checks that listing, writing and deleting work.

The endpoint is filled in for you: `https://s3.<region>.io.cloud.ovh.net`.

## One bucket or several?

Start with a shared one: each app stays inside its prefix and cannot leave it. Use another bucket when you need another region, another provider or separate credentials.

The bucket and prefix of an app cannot be changed after it is created.
