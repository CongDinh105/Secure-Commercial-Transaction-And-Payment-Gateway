import React from 'react'
import './index.css'

const EmailInput = () => {
  return (
    <div className='auth-input email-wrapper'>
        <label htmlFor="email">Email: </label>
        <input type="email" id='email' placeholder='abc@xyz.com' required/>
    </div>
  )
}

export default EmailInput