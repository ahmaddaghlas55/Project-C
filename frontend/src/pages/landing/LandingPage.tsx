import { Nav } from './sections/Nav';
import { Hero } from './sections/Hero';
import { TryItDemo } from './sections/TryItDemo';
import { Features } from './sections/Features';
import { Footer } from './sections/Footer';

export function LandingPage() {
  return (
    <>
      <Nav />
      <main>
        <Hero />
        <TryItDemo />
        <Features />
      </main>
      <Footer />
    </>
  );
}
