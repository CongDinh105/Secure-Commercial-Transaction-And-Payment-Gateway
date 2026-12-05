import React from 'react'
import WebName from './WebName'
import Navbar from './Navbar'
import Account from './Account'
import './index.css'

const Topbar = () => {
  return (
    <div className='top-bar-wrapper'>
        <WebName/>
        <Navbar/>
        <Account/>
    </div>
  )
}

export default Topbar