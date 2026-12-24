function noise(i: number) {
    const n = Math.sin(i * 71.83) * 19872.51;
    return n - Math.floor(n);
}

function Pines({ count, y, size, color }: { count: number; y: number; size: number; color: string }) {
    return (
        <g fill={color}>
            {Array.from({ length: count }, (_, i) => {
                const x = (800 * i) / count;
                const height = size * (0.25 + noise(i + size) * 0.75);
                return <use key={i} href="#pine" transform={`translate(${x} ${y}) scale(${height / 100})`} />;
            })}
        </g>
    );
}

export default function NightLake() {
    return (
        <svg
            className="absolute inset-0 size-full"
            viewBox="0 0 800 920"
            preserveAspectRatio="xMidYMid slice"
            aria-hidden
        >
            <defs>
                <linearGradient id="sky" x2="0" y2="1">
                    <stop stopColor="#111f40" />
                    <stop offset=".25" stopColor="#12607b" />
                    <stop offset=".43" stopColor="#45d5b7" />
                    <stop offset=".54" stopColor="#ffd693" />
                    <stop offset=".65" stopColor="#194961" />
                </linearGradient>
                <radialGradient id="shine">
                    <stop stopColor="#c9fff0" />
                    <stop offset="1" stopColor="#58ffd6" stopOpacity="0" />
                </radialGradient>
                <linearGradient id="water" x2="0" y2="1">
                    <stop stopColor="#65eacb" />
                    <stop offset=".35" stopColor="#137b81" />
                    <stop offset="1" stopColor="#122b43" />
                </linearGradient>
                <linearGradient id="glow" x2="0" y2="1">
                    <stop stopColor="#287d7d" stopOpacity=".1" />
                    <stop offset=".72" stopColor="#0d1627" />
                </linearGradient>
                <path
                    id="pine"
                    d="M0-100L-8-70L-4-72L-14-50L-8-53L-19-30L-12-32L-24-8L-2-14V0H2V-14L24-8L12-32L19-30L8-53L14-50L4-72L8-70Z"
                />
                <path id="star" d="M0-12Q1-1 9 0Q1 1 0 12Q-1 1-9 0Q-1-1 0-12Z" />
            </defs>
            <path fill="url(#sky)" d="M0 0H800V920H0Z" />
            <circle cx="426" cy="343" r="320" fill="url(#shine)" />
            <circle cx="426" cy="343" r="105" fill="#e5fff2" />
            <g fill="#edfff1">
                {Array.from({ length: 130 }, (_, i) => (
                    <circle
                        key={i}
                        cx={noise(i) * 800}
                        cy={noise(i + 381) * 346}
                        r={noise(i + 40) * 1.6}
                        opacity={0.35 + noise(i + 93) * 0.65}
                    />
                ))}
                <use href="#star" x="174" y="221" />
                <use href="#star" x="568" y="137" />
                <use href="#star" x="659" y="298" />
            </g>
            <path
                d="M112 196C250 42 347 87 298 136S266 238 465 119"
                stroke="#e4fff7"
                fill="none"
                strokeWidth="2.3"
                strokeDasharray="6 10"
                strokeLinecap="round"
            />
            <g transform="translate(450 88) rotate(-14)">
                <path d="M0 18L95 0L30 37Z" fill="#fff6e3" />
                <path d="M30 37L95 0L44 45L28 63Z" fill="#ff8f71" />
                <path d="M28 63L37 42L49 50Z" fill="#b94e4f" />
                <path d="M37 42L95 0L68 69Z" fill="#ffd1a8" />
            </g>
            <g fill="#b8ffee" opacity=".51">
                <path d="M0 333Q129 305 158 317T303 323Q222 345 0 345ZM501 310Q589 308 653 279L800 253V270Q730 312 501 310Z" />
                <path d="M253 391Q333 379 350 370L439 371L504 393ZM623 335L800 299V336Z" />
            </g>
            <path
                fill="#54b5a7"
                d="M0 469L123 360L177 384L215 362L315 425L352 412L396 437L502 365L536 381L679 315L800 405V500H0Z"
            />
            <path fill="#277487" d="M0 342L104 356L209 439L279 411L405 478L587 404L607 415L708 363L800 339V516H0Z" />
            <path fill="#13445b" d="M0 370Q150 398 226 459T441 486Q672 451 800 358V526H0Z" />
            <Pines count={126} y={521} size={38} color="#13394c" />
            <path fill="url(#water)" d="M0 512H800V773H0Z" />
            {Array.from({ length: 111 }, (_, i) => (
                <rect
                    fill="#acffea"
                    key={i}
                    x={70 + noise(i + 10) * 640}
                    y={515 + noise(i + 258) * 125}
                    opacity={noise(i + 553) * 0.55}
                    width={noise(i) * 62}
                    height="1.8"
                    rx="1"
                />
            ))}
            {Array.from({ length: 24 }, (_, i) => (
                <rect
                    key={i}
                    fill="#edffcf"
                    opacity={1 - i / 27}
                    x={390 + noise(i + 9) * 35}
                    y={514 + i * 4}
                    width={noise(i) * 56 + 24}
                    height="2"
                    rx="1"
                />
            ))}
            <g fill="#0b293e">
                <path d="M0 432Q128 522 289 544L0 550ZM800 389Q698 526 536 531L800 552Z" />
                <use href="#pine" transform="translate(125 517) scale(1.6)" />
                <use href="#pine" transform="translate(172 531) scale(1.15)" />
                <use href="#pine" transform="translate(599 533) scale(.89)" />
                <use href="#pine" transform="translate(649 535) scale(1.68)" />
                <use href="#pine" transform="translate(708 533) scale(2.4)" />
            </g>
            <g fill="#0d192b">
                <use href="#pine" transform="translate(65 672) scale(4.7)" />
                <use href="#pine" transform="translate(120 682) scale(2.06)" />
                <use href="#pine" transform="translate(741 656) scale(4.7)" />
                <use href="#pine" transform="translate(679 705) scale(2.35)" />
                <path d="M0 548Q122 666 263 642T470 638Q670 700 800 526V920H0Z" />
            </g>
            <path fill="url(#glow)" d="M0 570H800V920H0Z" />
            <g transform="translate(335 624) rotate(-5)">
                <path
                    d="M-34-54Q-70-76-50-145L-18-121Q0-125 20-120L55-146Q71-71 37-54Q80 28 0 27T-34-54"
                    fill="#ffbd80"
                />
                <path d="M-40-52Q-78 2-139-19Q-134 24-79 5L-115 27Q-60 39-37-36" fill="#ec644b" />
                <path d="M-45-60Q0-47 43-60L46-39Q-1-23-48-40Z" fill="#ff775f" />
                <path d="M-34 17Q-105 46-113 10" stroke="#ffbd80" strokeWidth="16" strokeLinecap="round" fill="none" />
            </g>
            <g transform="translate(461 629) rotate(6)">
                <path d="M-31-40Q-56-55-43-119L-18-98H16L44-119Q55-58 30-40Q67 23 0 23T-31-40" fill="#c4f4ed" />
                <path d="M30 15Q94 38 86 4" stroke="#c4f4ed" strokeWidth="15" strokeLinecap="round" fill="none" />
                <path d="M-48-62C-57-141 55-142 48-62" fill="none" stroke="#203650" strokeWidth="11" />
                <rect x="-59" y="-85" width="26" height="44" rx="12" fill="#4edeb2" stroke="#203650" strokeWidth="6" />
                <rect x="34" y="-85" width="26" height="44" rx="12" fill="#4edeb2" stroke="#203650" strokeWidth="6" />
            </g>
            <g fill="#ffe69d">
                <use href="#star" x="248" y="557" />
                <use href="#star" x="598" y="601" />
                {Array.from({ length: 22 }, (_, i) => (
                    <circle key={i} cx={noise(i + 6) * 800} cy={541 + noise(i + 33) * 159} r={noise(i + 87) * 2.7} />
                ))}
            </g>
        </svg>
    );
}
