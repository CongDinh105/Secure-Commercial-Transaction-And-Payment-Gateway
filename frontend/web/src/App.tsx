import {BrowserRouter, Route, Routes} from "react-router-dom"
import LoginPage from "./pages/LoginPage"
import RegisterPage from "./pages/RegisterPage"
import ProductsListingPage from "./pages/ProductsListingPage"
import Topbar from "./components/Topbar/Topbar"
import './index.css'

function App() {
  return (
    <>
      <BrowserRouter>
        <Topbar/>

        <Routes>
          {/* public routes */}
          <Route
            path="/login"
            element={<LoginPage/>}
          />

          <Route
            path="/register"
            element={<RegisterPage/>}
          />

          <Route
            path="/products"
            element={<ProductsListingPage/>}
          />
        </Routes>

      </BrowserRouter>
    </>
  )
}

export default App
