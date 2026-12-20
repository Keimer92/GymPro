import { Call } from '@wailsio/runtime';

// Se llama por nombre para no depender de bindings regenerados antes del build.
export function checkWhatsAppNumber(number: string): Promise<boolean> {
    return Call.ByName('gympro.WhatsappService.CheckWhatsAppNumber', number) as Promise<boolean>;
}
