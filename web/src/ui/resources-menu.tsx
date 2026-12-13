import { Menu } from '@base-ui/react/menu';
import { ChevronDown } from 'lucide-react';
import { Link } from 'react-router';
import { cn } from '../lib/utils';

const groups = [
  {
    label: 'Learn',
    items: [
      { to: '/blog', title: 'Blog', copy: 'Guides and Go runtime deep dives' },
      { to: '/lab/learn', title: 'Labs', copy: '46 predict-first concurrency labs' },
    ],
  },
  {
    label: 'Compare',
    items: [
      { to: '/vs/go-tool-trace', title: 'vs go tool trace', copy: 'The same traces, side by side' },
      { to: '/vs/gotraceui', title: 'vs Gotraceui', copy: 'Browser lab or desktop viewer' },
    ],
  },
  {
    label: 'Build',
    items: [
      { to: '/mcp', title: 'MCP server', copy: 'Let AI assistants read your traces' },
      { to: '/local', title: 'Install the CLI', copy: 'Capture traces from your own code' },
    ],
  },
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
        <Menu.Positioner sideOffset={8} align="end" className="z-50">
          <Menu.Popup className="w-[min(340px,calc(100vw-24px))] origin-[var(--transform-origin)] rounded-xl border border-neutral-200 bg-white p-1.5 shadow-lg shadow-black/10 outline-none transition-[opacity,transform] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] data-[ending-style]:scale-[0.97] data-[ending-style]:opacity-0 data-[starting-style]:scale-[0.97] data-[starting-style]:opacity-0 motion-reduce:transition-none dark:border-neutral-800 dark:bg-neutral-900">
            {groups.map((group, index) => (
              <Menu.Group
                key={group.label}
                className={cn(
                  index > 0 && 'mt-1 border-t border-neutral-100 pt-1 dark:border-neutral-800',
                )}
              >
                <Menu.GroupLabel className="px-2.5 pt-2 pb-1 font-mono text-[10px] tracking-[0.14em] text-neutral-500 uppercase dark:text-neutral-400">
                  {group.label}
                </Menu.GroupLabel>
                {group.items.map((item) => (
                  <Menu.LinkItem
                    key={item.to}
                    render={<Link to={item.to} />}
                    className="flex flex-col gap-0.5 rounded-lg px-2.5 py-2 no-underline outline-none data-[highlighted]:bg-neutral-100 dark:data-[highlighted]:bg-neutral-800"
                  >
                    <span className="text-[13px] font-medium text-neutral-900 dark:text-neutral-100">
                      {item.title}
                    </span>
                    <span className="text-[12px] text-neutral-500 dark:text-neutral-400">
                      {item.copy}
                    </span>
                  </Menu.LinkItem>
                ))}
              </Menu.Group>
            ))}
          </Menu.Popup>
        </Menu.Positioner>
      </Menu.Portal>
    </Menu.Root>
  );
}
