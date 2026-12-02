import { resolveTemplateMeta } from '@psychology/ui';
import type { SiteTemplate } from '../contract.js';
import Header from './Header.astro';
import Footer from './Footer.astro';
import HomeHero from './HomeHero.astro';
import CourseCard from '../family-clinic/CourseCard.astro';
import WorkshopCard from '../family-clinic/WorkshopCard.astro';
import BlogCard from '../family-clinic/BlogCard.astro';
import Shell from './Shell.astro';

export const soloTherapistTemplate: SiteTemplate = {
  meta: resolveTemplateMeta('solo-therapist'),
  components: {
    Header,
    Footer,
    HomeHero,
    CourseCard,
    WorkshopCard,
    BlogCard,
    Shell,
  },
};

export default soloTherapistTemplate;
