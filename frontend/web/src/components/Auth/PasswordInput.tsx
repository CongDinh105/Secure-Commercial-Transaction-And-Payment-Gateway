import React from 'react'
import './index.css'

export const PasswordInput = () => {
  return (
    <div className='auth-input password-wrapper'>
        <label htmlFor="password">Password: </label>
        <input type="password" id='password' placeholder='thispasswordissosecuretrustme' required/>
    </div>
  )
}
