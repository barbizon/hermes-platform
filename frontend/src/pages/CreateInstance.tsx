import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { InstanceForm } from '../components/InstanceForm';
import { api } from '../api';
import { emptyEnv, defaultConfig } from '../types';

export function CreateInstance() {
  const nav = useNavigate();
  const [info, setInfo] = useState<string | null>(null);

  const submit = async (v: { name: string; env: any; config: any }) => {
    setInfo('Creating instance and starting container…');
    const rec = await api.create(v);
    nav(`/instances/${rec.id}`);
  };

  return (
    <div>
      <div className="topbar">
        <h1>New instance</h1>
        <Link to="/" className="btn">← Back</Link>
      </div>
      {info && <div className="banner banner-info">{info}</div>}
      <InstanceForm
        initialName=""
        initialEnv={emptyEnv()}
        initialConfig={defaultConfig()}
        submitLabel="Create & start"
        onSubmit={submit}
      />
    </div>
  );
}
