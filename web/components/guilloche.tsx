/** The fine engraved lines of a banknote. The numbers in `seed` shape the
 *  pattern, so the same book and period always get the same one. */
const f = (n: number) => n.toFixed(1);

function ring(radius: number, depth: number, lobes: number, phase: number, twist: number) {
  let d = "";
  const steps = lobes * 14;
  for (let i = 0; i <= steps; i++) {
    const t = (i / steps) * Math.PI * 2;
    const r = radius * (1 - depth + depth * Math.sin(lobes * t + phase) * (1 + twist * Math.cos(3 * t)));
    d += `${i ? "L" : "M"}${f(100 + r * Math.cos(t))} ${f(100 + r * Math.sin(t))}`;
  }
  return d + "Z";
}

export function Rosette({ seed, className = "" }: { seed: number[]; className?: string }) {
  const [a = 0, b = 0, c = 0] = seed.map(n => Math.abs(Math.round(n)) % 997);
  const rings = [
    { radius: 97, depth: .15 + (a % 5) * .014, lobes: 14 + (a % 9), lines: 9, second: false },
    { radius: 68, depth: .24 + (b % 5) * .016, lobes: 8 + (b % 7), lines: 8, second: true },
    { radius: 36, depth: .34, lobes: 5 + (c % 5), lines: 6, second: false },
  ];
  return (
    <svg className={`rosette ${className}`} viewBox="0 0 200 200" aria-hidden="true" focusable="false">
      {rings.map((r, k) => (
        <g key={k} className={r.second ? "second" : undefined}>
          {Array.from({ length: r.lines }, (_, i) => <path key={i} d={ring(r.radius, r.depth, r.lobes, (i / r.lines) * Math.PI * 2, (c % 4) * .06)} />)}
        </g>
      ))}
    </svg>
  );
}

export function Waves({ seed }: { seed: number }) {
  const p = Math.abs(seed) % 7;
  const line = (i: number) => {
    let d = "";
    for (let x = 0; x <= 1000; x += 10) {
      const y = 100 + Math.sin(x / (90 + p * 6) + i * .16) * (52 - i * 1.1) + Math.sin(x / 37 + i * .3) * 9 + (i - 11) * 4.200;
      d += `${x ? "L" : "M"}${x} ${f(y)}`;
    }
    return d;
  };
  return <svg className="waves" viewBox="0 0 1000 200" preserveAspectRatio="none" aria-hidden="true" focusable="false">{Array.from({ length: 22 }, (_, i) => <path key={i} d={line(i)} />)}</svg>;
}
