import { BrowserRouter as Router, Route, Routes } from 'react-router-dom';
import ProductList from './components/ProductList';

const App = () => {
  return (
    <Router>
      <div>
        <h1>E-Commerce Application</h1>
        <Routes>
          <Route path="/" exact component={ProductList} />
        </Routes>
      </div>
    </Router>
  );
};

export default App;