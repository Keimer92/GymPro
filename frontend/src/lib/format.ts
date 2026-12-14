import { format, isValid, parseISO } from 'date-fns';
import { es } from 'date-fns/locale';

/** Importe con el formato usado en el resto de GymPro (C$ y locale es-NI). */
export function money(value: number | null | undefined): string {
    return (
        'C$ ' +
        (value ?? 0).toLocaleString('es-NI', {
            minimumFractionDigits: 2,
            maximumFractionDigits: 2,
        })
    );
}

/** Importe corto para ejes y tooltips: C$ 1,2k. */
export function compactMoney(value: number): string {
    const abs = Math.abs(value);
    if (abs >= 1000) {
        return (
            'C$ ' +
            (value / 1000).toLocaleString('es-NI', { maximumFractionDigits: 1 }) +
            'k'
        );
    }
    return 'C$ ' + Math.round(value).toLocaleString('es-NI');
}

export function compactNumber(value: number): string {
    return (value ?? 0).toLocaleString('es-NI');
}

/** "12 dic" a partir de un ISO yyyy-MM-dd. */
export function shortDate(iso: string): string {
    const date = parseISO(iso);
    return isValid(date) ? format(date, 'd MMM', { locale: es }) : iso;
}

/** "Domingo 13 de diciembre" para la cabecera del resumen. */
export function longDate(date: Date = new Date()): string {
    const text = format(date, "EEEE d 'de' MMMM", { locale: es });
    return text.charAt(0).toUpperCase() + text.slice(1);
}
