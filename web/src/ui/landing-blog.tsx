import { ArrowUpRight } from 'lucide-react';
import { Link } from 'react-router';
import { formatDate } from '../blog/parse';
import { posts } from '../blog/posts';

export function LandingBlog() {
  if (posts.length === 0) return null;
  return (
    <section className="landing-section" id="blog" aria-labelledby="blog-title">
      <p className="landing-kicker">Blog</p>
      <h2 id="blog-title" className="mb-8! text-balance">
        Guides from the lab.
      </h2>
      <div className="grid gap-3 md:grid-cols-2">
        {posts.slice(0, 2).map((post) => (
          <Link
            key={post.slug}
            to={`/blog/${post.slug}`}
            className="group flex flex-col overflow-hidden rounded-xl border border-neutral-200 no-underline transition-colors hover:border-neutral-300 dark:border-neutral-800 dark:hover:border-neutral-700"
          >
            <img
              src={post.image}
              alt={post.imageAlt}
              loading="lazy"
              className="aspect-video w-full object-cover object-top"
            />
            <div className="flex flex-1 flex-col gap-2 p-5">
              <time
                dateTime={post.date}
                className="text-[13px] text-neutral-500 dark:text-neutral-400"
              >
                {formatDate(post.date)}
              </time>
              <h3 className="m-0 text-[19px] leading-snug font-semibold text-neutral-900 dark:text-neutral-100">
                {post.title}
              </h3>
              <p className="m-0 line-clamp-2 text-[14px] leading-relaxed text-neutral-600 dark:text-neutral-400">
                {post.description}
              </p>
            </div>
          </Link>
        ))}
      </div>
      <Link className="landing-text-link mt-6" to="/blog">
        All posts <ArrowUpRight size={15} />
      </Link>
    </section>
  );
}
