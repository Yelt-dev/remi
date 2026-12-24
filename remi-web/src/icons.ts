import type { Component } from 'vue'
import {
  PhBarbell, PhBell, PhBroom, PhCake, PhCreditCard, PhEnvelopeSimple, PhHeart, PhPhoneCall, PhPiggyBank,
  PhPill, PhTelegramLogo, PhWhatsappLogo,
} from '@phosphor-icons/vue'

// Icons stand in for the kind's emoji in the web UI; the emoji stays in the
// messages sent out, where icons can't render (context/09_Design_System §7).
export const KIND_ICON: Record<string, Component> = {
  tarea: PhBroom,
  ejercicio: PhBarbell,
  medicamento: PhPill,
  llamada: PhPhoneCall,
  pago: PhCreditCard,
  cumpleanos: PhCake,
  aniversario: PhHeart,
  ahorro: PhPiggyBank,
  otro: PhBell,
}

export const CHANNEL_ICON: Record<string, Component> = {
  telegram: PhTelegramLogo,
  email: PhEnvelopeSimple,
  whatsapp: PhWhatsappLogo,
}
