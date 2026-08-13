import { startRouter } from './router';
import { registerAuthViews } from './views/auth';
import './views/home';
import './views/coz';
import './views/sonuc';
import './views/analiz';
import './views/konu';

registerAuthViews();

const app = document.getElementById('app')!;
startRouter(app);