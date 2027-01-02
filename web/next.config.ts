import type { NextConfig } from "next";

// Apps that show a card for a link. Signal calls itself WhatsApp, and iMessage facebookexternalhit.
const CARD_APPS =
  "(?:WhatsApp/.*|.*(?:facebookexternalhit|Facebot|Twitterbot|Slackbot|Discordbot|TelegramBot|LinkedInBot|SkypeUriPreview|redditbot|Pinterestbot|vkShare|Mastodon|Bluesky).*)";
const has = [{ type: "header" as const, key: "user-agent", value: CARD_APPS }];

export default {
  experimental: { goRoutes: true },
  allowedDevOrigins: ["127.0.0.1"],
  rewrites: async () => ({
    beforeFiles: [
      { source: "/show/:id", has, destination: "/preview/:id" },
      { source: "/watch/:id/:ep", has, destination: "/preview/:id/:ep" },
    ],
    afterFiles: [],
    fallback: [],
  }),
} satisfies NextConfig;
