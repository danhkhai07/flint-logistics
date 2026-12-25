// A page that breaks shows a message and a way out, never an empty window.
import { Component, type ReactNode } from 'react';

export default class Safe extends Component<{ children: ReactNode }, { error: unknown }> {
  override state = { error: null };
  static getDerivedStateFromError(error: unknown) { return { error }; }
  override render() {
    if (!this.state.error) return this.props.children;
    return <div className="empty crash" role="alert"><p><b>Trang này gặp lỗi khi mở.</b></p>
      <div><button className="button primary" onClick={() => window.location.reload()}>Tải lại trang</button><a className="button" href="./">Về trang đầu</a></div></div>;
  }
}
