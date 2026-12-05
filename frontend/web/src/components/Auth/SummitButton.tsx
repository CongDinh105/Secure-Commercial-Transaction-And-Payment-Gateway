import React from 'react'

interface SummitButtonProps {
  label: string;
}

const SummitButton = ({label}: SummitButtonProps) => {
  return (
    <div>
        <button type='submit' className='summit'>{label}</button>
    </div>
  )
}

export default SummitButton