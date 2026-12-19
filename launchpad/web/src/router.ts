import { useEffect, useState } from "react";

// A tiny router: four pages do not need a routing library.
export type Route = "previews" | "catalog" | "new-service" | "platform";

const paths: Record<Route, string> = {
  previews: "/",
  catalog: "/catalog",
  "new-service": "/new-service",
  platform: "/platform",
};

function routeFromPath(path: string): Route {
  const found = (Object.keys(paths) as Route[]).find((r) => paths[r] === path);
  return found ?? "previews";
}

export function hrefFor(route: Route): string {
  return paths[route];
}

export function useRoute(): [Route, (r: Route) => void] {
  const [route, setRoute] = useState<Route>(() => routeFromPath(window.location.pathname));
  useEffect(() => {
    const onPop = () => setRoute(routeFromPath(window.location.pathname));
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, []);
  const go = (r: Route) => {
    if (r !== route) window.history.pushState(null, "", paths[r]);
    setRoute(r);
    window.scrollTo(0, 0);
  };
  return [route, go];
}
