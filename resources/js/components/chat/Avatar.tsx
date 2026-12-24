import type { Person } from './shared';
const palette = ['bg-mint', 'bg-[#ffc890]', 'bg-[#abbafa]', 'bg-coral', 'bg-[#a7e2f6]'];
export default function Avatar({ person }: { person: Person }) {
    return (
        <span
            aria-hidden
            className={
                'grid size-9 shrink-0 place-items-center rounded-full font-extrabold text-ink ' +
                palette[Number(person.id.slice(-2)) % palette.length]
            }
        >
            {Array.from(person.name)[0]?.toUpperCase()}
        </span>
    );
}
