import { startRouter } from './router';
import { registerAuthViews } from './views/auth';
import './views/home';
import './views/coz';
import './views/sonuc';
import './views/analiz';

registerAuthViews();

const app = document.getElementById('app')!;
startRouter(app);