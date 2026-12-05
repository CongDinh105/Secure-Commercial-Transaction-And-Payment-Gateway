import React from 'react'
import EmailInput from './EmailInput'
import {PasswordInput} from './PasswordInput'
import SummitButton from './SummitButton'

const LoginForm = () => {
  return (
    <main className='auth-form'>
        <section>
            <h2>Đăng nhập</h2>
        </section>
        <form action="POST">
            <EmailInput/>
            <PasswordInput/>
            <SummitButton label='Đăng nhập'/>
        </form>
    </main> 
  )
}

export default LoginForm