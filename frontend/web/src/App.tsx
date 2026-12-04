import {BrowserRouter, Route, Routes} from "react-router"
import LoginPage from "./pages/LoginPage"
import RegisterPage from "./pages/RegisterPage"
import ProductsListingPage from "./pages/ProductsListingPage"

function App() {
  return (
    <>
      <BrowserRouter>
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
