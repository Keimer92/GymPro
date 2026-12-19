export interface PaginatedResult<T> {
    items: T[];
    page: number;
    totalItems: number;
    totalPages: number;
}

/**
 * Paginación cliente sobre una colección ya filtrada. La página devuelta se
 * limita al rango válido para evitar páginas vacías tras cambiar filtros.
 */
export function paginate<T>(items: T[], currentPage: number, pageSize: number): PaginatedResult<T> {
    const totalItems = items.length;
    const totalPages = Math.max(1, Math.ceil(totalItems / pageSize));
    const page = Math.min(Math.max(1, currentPage), totalPages);
    const start = (page - 1) * pageSize;
    return {
        items: items.slice(start, start + pageSize),
        page,
        totalItems,
        totalPages,
    };
}
