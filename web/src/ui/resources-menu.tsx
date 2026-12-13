import { Menu } from '@base-ui/react/menu';
import { ChevronDown, FlaskConical, GitCompareArrows, Newspaper, Trophy } from 'lucide-react';
import { Link } from 'react-router';
import { cn } from '../lib/utils';

const item =
  'flex items-center gap-2.5 rounded-md px-3 py-2 text-[14px] text-neutral-800 no-underline outline-none data-[highlighted]:bg-neutral-100 dark:text-neutral-200 dark:data-[highlighted]:bg-neutral-800';
const icon = 'size-4 shrink-0 text-neutral-500 dark:text-neutral-400';
const links = [
  { to: '/lab/learn', label: 'Labs', Icon: FlaskConical },
  { to: '/blog', label: 'Blog', Icon: Newspaper },
  { to: '/lab/challenges', label: 'Challenges', Icon: Trophy },
  { to: '/vs/go-tool-trace', label: 'Compare', Icon: GitCompareArrows },
];

export function ResourcesMenu({ className }: { className?: string }) {
  return (
    <Menu.Root>
      <Menu.Trigger
        className={cn(
          'group inline-flex h-10 items-center gap-1 rounded-md px-2 text-[14px] font-medium text-neutral-600 outline-none hover:text-neutral-950 focus-visible:ring-2 focus-visible:ring-blue-500/50 data-[popup-open]:text-neutral-950 dark:text-neutral-400 dark:hover:text-neutral-50 dark:data-[popup-open]:text-neutral-50',
          className,
        )}
      >
        Resources
        <ChevronDown
          size={14}
          aria-hidden="true"
          className="transition-transform duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] group-data-[popup-open]:rotate-180 motion-reduce:transition-none"
        />
      </Menu.Trigger>
      <Menu.Portal>
        <Menu.Positioner sideOffset={8} align="start" className="z-50">
          <Menu.Popup className="w-48 origin-[var(--transform-origin)] rounded-lg border border-neutral-200 bg-white p-1.5 shadow-lg shadow-black/5 outline-none transition-[opacity,transform] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] data-[ending-style]:scale-[0.97] data-[ending-style]:opacity-0 data-[starting-style]:scale-[0.97] data-[starting-style]:opacity-0 motion-reduce:transition-none dark:border-neutral-800 dark:bg-neutral-900">
            {links.map(({ to, label, Icon }) => (
              <Menu.LinkItem key={to} render={<Link to={to} />} className={item}>
                <Icon aria-hidden="true" className={icon} />
                {label}
              </Menu.LinkItem>
            ))}
          </Menu.Popup>
        </Menu.Positioner>
      </Menu.Portal>
    </Menu.Root>
  );
}
