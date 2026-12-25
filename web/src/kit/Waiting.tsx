import { asset } from '../shared/site';

/** The same truck as in index.html, so that the picture stands still from the first moment until the app is there. */
export const Waiting = () => <div className="boot" role="status"><img src={asset('/trucks/medium.webp')} alt="" /><div><i /></div><p>Đang mở…</p></div>;
