// The page behind the link that a customer gets. It loads only what it shows.
import { Waiting } from '../../kit/Waiting';
import { useEffect, useState } from 'react';
import './fonts';
import './css/theme.css';
import './css/base.css';
import './css/logistics.css';
import './css/motion.css';
import { places } from '../../domains/transport/api';
import { DRAWINGS } from '../../domains/transport/drawings';
import { Track } from '../../domains/transport/Track';
import { setPlaces } from '../../domains/transport/words';
import { setDrawings } from '../../kit/icons';
import { message, read } from '../../shared/api';
import { setFormats } from '../../shared/format';
import type { App } from '../../shared/types.gen';
import { setAccent } from './accent';

setDrawings(DRAWINGS);
export default function Guest({ first, code }: { first: App; code: string }) {
  const [ready, setReady] = useState(false); const [error, setError] = useState('');
  useEffect(() => { setFormats(first); setAccent(first.brand.accent); document.title = 'Theo dõi đơn hàng'; read(places).then((p) => { setPlaces(p.places, p.roads); setReady(true); }).catch((e: unknown) => setError(message(e))); }, []);
  return <main className="guest">{ready ? <Track code={code} /> : error ? <p className="empty">{error}</p> : <Waiting />}</main>;
}
