import { useFormContext } from '@inertiajs/react';
import { ArrowRight, Eye, EyeOff, LoaderCircle, LockKeyhole, type LucideIcon } from 'lucide-react';
import { type InputHTMLAttributes, useState } from 'react';

type FieldProps = InputHTMLAttributes<HTMLInputElement> & { name: string; label: string; icon?: LucideIcon };

export function Field({ label, name, icon: Icon, type, ...props }: FieldProps) {
    const error = useFormContext()?.errors[name];
    const [visible, setVisible] = useState(false);
    return (
        <div>
            <label htmlFor={name} className="mb-2 block font-semibold">
                {label}
            </label>
            <div className="relative">
                {Icon && (
                    <Icon
                        size={18}
                        className="pointer-events-none absolute top-1/2 left-4 -translate-y-1/2 text-muted"
                    />
                )}
                <input
                    id={name}
                    name={name}
                    type={visible ? 'text' : type}
                    required
                    aria-invalid={!!error}
                    aria-describedby={error ? name + '-error' : undefined}
                    className={'field ' + (Icon ? 'pl-11 ' : '') + (type === 'password' ? 'pr-12' : '')}
                    {...props}
                />
                {type === 'password' && (
                    <button
                        type="button"
                        onClick={() => setVisible(!visible)}
                        aria-label={(visible ? 'Sembunyikan ' : 'Tampilkan ') + label.toLowerCase()}
                        className="icon absolute top-1/2 right-2 -translate-y-1/2"
                    >
                        {visible ? <EyeOff size={18} /> : <Eye size={18} />}
                    </button>
                )}
            </div>
            {error && (
                <p id={name + '-error'} role="alert" className="mt-1.5 text-xs text-coral">
                    {error}
                </p>
            )}
        </div>
    );
}

export function NewPassword() {
    return (
        <>
            <Field
                name="password"
                type="password"
                label="Kata sandi"
                placeholder="Minimal 8 karakter"
                autoComplete="new-password"
                minLength={8}
                maxLength={72}
                icon={LockKeyhole}
            />
            <Field
                name="password_confirmation"
                type="password"
                label="Konfirmasi kata sandi"
                placeholder="Ulangi kata sandi"
                autoComplete="new-password"
                icon={LockKeyhole}
            />
        </>
    );
}

export function Submit({ label }: { label: string }) {
    const form = useFormContext();
    return (
        <button className="primary w-full py-3.5 text-[15px]" type="submit" disabled={form?.processing}>
            {form?.processing ? (
                <>
                    <LoaderCircle className="animate-spin" size={18} />
                    Memproses…
                </>
            ) : (
                <>
                    {label}
                    <ArrowRight size={18} />
                </>
            )}
        </button>
    );
}
