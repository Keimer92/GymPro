import { z } from "zod";

export const CreateMemberSchema = z.object({
    full_name: z.string().min(1, "El nombre es requerido").max(100),
    email: z.string().email("Email inválido").nullable().optional(),
    phone: z.string().max(20).nullable().optional(),
    sex: z.enum(["Masculino", "Femenino"]).nullable().optional(),
    fingerprint_id: z.string().nullable().optional(),
    registration_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Formato de fecha inválido"),
});

export const UpdateMemberSchema = CreateMemberSchema.extend({
    id: z.string().uuid("ID inválido"),
});

export const CreatePaymentSchema = z.object({
    member_id: z.string().uuid("ID de miembro inválido"),
    plan_id: z.string().nullable().optional(),
    amount: z.number().positive("El monto debe ser positivo"),
    payment_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Formato de fecha inválido"),
});

export const CreateUserSchema = z.object({
    username: z.string().min(3, "Mínimo 3 caracteres").max(50),
    password: z.string().min(6, "Mínimo 6 caracteres"),
    full_name: z.string().min(1, "El nombre es requerido"),
    role: z.string(),
});

export const CreateProductSchema = z.object({
    name: z.string().min(1, "El nombre es requerido").max(100),
    description: z.string().max(500).nullable().optional(),
    price: z.number().min(0, "El precio no puede ser negativo"),
    cost: z.number().min(0).nullable().optional(),
    stock: z.number().int().min(0, "El stock no puede ser negativo"),
    min_stock: z.number().int().min(0).nullable().optional(),
    barcode: z.string().max(50).nullable().optional(),
    category: z.string().nullable().optional(),
});

export const LoginSchema = z.object({
    username: z.string().min(1, "El usuario es requerido"),
    password: z.string().min(1, "La contraseña es requerida"),
});

export type CreateMemberInput = z.infer<typeof CreateMemberSchema>;
export type UpdateMemberInput = z.infer<typeof UpdateMemberSchema>;
export type CreatePaymentInput = z.infer<typeof CreatePaymentSchema>;
export type CreateUserInput = z.infer<typeof CreateUserSchema>;
export type CreateProductInput = z.infer<typeof CreateProductSchema>;
export type LoginInput = z.infer<typeof LoginSchema>;
