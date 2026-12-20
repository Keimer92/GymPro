export interface Country {
    iso: string;
    name: string;
    dial: string;
}

// Mismo listado y orden que el selector de ELA Academy.
export const COUNTRIES: Country[] = [
    { iso: 'ni', name: 'Nicaragua', dial: '+505' },
    { iso: 'cr', name: 'Costa Rica', dial: '+506' },
    { iso: 'hn', name: 'Honduras', dial: '+504' },
    { iso: 'sv', name: 'El Salvador', dial: '+503' },
    { iso: 'gt', name: 'Guatemala', dial: '+502' },
    { iso: 'pa', name: 'Panamá', dial: '+507' },
    { iso: 'mx', name: 'México', dial: '+52' },
    { iso: 'us', name: 'Estados Unidos', dial: '+1' },
    { iso: 'ca', name: 'Canadá', dial: '+1' },
    { iso: 'es', name: 'España', dial: '+34' },
    { iso: 'co', name: 'Colombia', dial: '+57' },
    { iso: 've', name: 'Venezuela', dial: '+58' },
    { iso: 'ec', name: 'Ecuador', dial: '+593' },
    { iso: 'pe', name: 'Perú', dial: '+51' },
    { iso: 'bo', name: 'Bolivia', dial: '+591' },
    { iso: 'cl', name: 'Chile', dial: '+56' },
    { iso: 'ar', name: 'Argentina', dial: '+54' },
    { iso: 'uy', name: 'Uruguay', dial: '+598' },
    { iso: 'py', name: 'Paraguay', dial: '+595' },
    { iso: 'br', name: 'Brasil', dial: '+55' },
    { iso: 'do', name: 'República Dominicana', dial: '+1' },
    { iso: 'pr', name: 'Puerto Rico', dial: '+1' },
];

export const DEFAULT_COUNTRY: Country = COUNTRIES[0];

export function flagUrl(country: Country): string {
    return `/flags/${country.iso}.svg`;
}

// Detecta el país a partir del número guardado. Los números locales antiguos
// (sin código de país) se interpretan como Nicaragua.
export function countryFromPhone(phone?: string | null): Country {
    const value = (phone ?? '').trim();
    if (!value) return DEFAULT_COUNTRY;
    const digits = value.replace(/\D/g, '');
    if (digits.length <= 8) return DEFAULT_COUNTRY;
    let best = DEFAULT_COUNTRY;
    let bestLen = 0;
    for (const c of COUNTRIES) {
        const d = c.dial.replace('+', '');
        if (digits.startsWith(d) && d.length > bestLen) {
            best = c;
            bestLen = d.length;
        }
    }
    return best;
}

export function phoneLocalPart(phone?: string | null, country = countryFromPhone(phone)): string {
    const value = (phone ?? '').trim();
    if (!value) return '';
    const digits = value.replace(/\D/g, '');
    const dial = country.dial.replace('+', '');
    if (digits.length > 8 && digits.startsWith(dial)) {
        return digits.substring(dial.length);
    }
    return digits;
}

// Devuelve el número listo para WhatsApp (solo dígitos, con código de país).
export function composePhone(country: Country, local: string): string {
    const digits = local.replace(/\D/g, '');
    if (!digits) return '';
    return `${country.dial.replace('+', '')}${digits}`;
}
