import { Database, Plus } from 'lucide-react';
import { useState } from 'react';
import { useBuckets } from '../../lib/queries';
import { Button, Empty, PageHeader, Query } from '../../ui';
import { BucketCard } from './BucketCard';
import { CreateBucket } from './CreateBucket';

export function BucketsPage() {
  const buckets = useBuckets();
  const [creating, setCreating] = useState(false);
  const add = <Button onClick={() => setCreating(true)}><Plus className="size-4" /> Register bucket</Button>;
  return (
    <>
      <PageHeader title="Buckets" text="S3-compatible buckets where apps store their files.">{add}</PageHeader>
      <Query query={buckets}>
        {(all) =>
          all.length === 0 ? (
            <Empty icon={<Database />} title="No buckets yet"><p>Register one that already exists at your provider. Several apps can share it.</p></Empty>
          ) : (
            <ul className="grid gap-4 lg:grid-cols-2" data-stagger>{all.map((b) => <BucketCard key={b.id} bucket={b} />)}</ul>
          )
        }
      </Query>
      {creating && <CreateBucket onClose={() => setCreating(false)} />}
    </>
  );
}
