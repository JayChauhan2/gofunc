import { Menu } from '@base-ui/react/menu';
import { ChevronDown, FlaskConical, GitCompareArrows, Newspaper } from 'lucide-react';
import { Link } from 'react-router';
import { cn } from '../lib/utils';

const item =
  'flex items-center gap-2.5 rounded-md px-3 py-2 text-[14px] text-neutral-800 no-underline outline-none data-[highlighted]:bg-neutral-100 dark:text-neutral-200 dark:data-[highlighted]:bg-neutral-800';
const icon = 'size-4 shrink-0 text-neutral-500 dark:text-neutral-400';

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
          <Menu.Popup className="w-60 origin-[var(--transform-origin)] rounded-lg border border-neutral-200 bg-white p-1.5 shadow-lg shadow-black/5 outline-none transition-[opacity,transform] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] data-[ending-style]:scale-[0.97] data-[ending-style]:opacity-0 data-[starting-style]:scale-[0.97] data-[starting-style]:opacity-0 motion-reduce:transition-none dark:border-neutral-800 dark:bg-neutral-900">
            <Menu.LinkItem render={<Link to="/lab/learn" />} className={item}>
              <FlaskConical aria-hidden="true" className={icon} />
              Labs
            </Menu.LinkItem>
            <Menu.LinkItem render={<Link to="/blog" />} className={item}>
              <Newspaper aria-hidden="true" className={icon} />
              Blog
            </Menu.LinkItem>
            <Menu.Group className="mt-1.5 border-t border-neutral-100 pt-1.5 dark:border-neutral-800">
              <Menu.GroupLabel className="px-3 pt-1 pb-1.5 text-[11px] tracking-[0.08em] text-neutral-400 uppercase dark:text-neutral-500">
                Compare
              </Menu.GroupLabel>
              <Menu.LinkItem render={<Link to="/vs/go-tool-trace" />} className={item}>
                <GitCompareArrows aria-hidden="true" className={icon} />
                gofunc vs go tool trace
              </Menu.LinkItem>
            </Menu.Group>
          </Menu.Popup>
        </Menu.Positioner>
      </Menu.Portal>
    </Menu.Root>
  );
}
