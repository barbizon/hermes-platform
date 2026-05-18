import { Routes, Route } from 'react-router-dom';
import { InstanceList } from './pages/InstanceList';
import { CreateInstance } from './pages/CreateInstance';
import { InstanceDetail } from './pages/InstanceDetail';

export default function App() {
  return (
    <div className="app">
      <Routes>
        <Route path="/" element={<InstanceList />} />
        <Route path="/new" element={<CreateInstance />} />
        <Route path="/instances/:id" element={<InstanceDetail />} />
      </Routes>
    </div>
  );
}
