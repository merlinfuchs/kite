import { discordEmojiUrl } from "@/tools/common/utils/discordCdn";
import { createContext, ReactNode, useContext, useState } from "react";
import * as PopoverPrimitive from "@radix-ui/react-popover";
import {
  ATTACHMENT_PREFIX,
  MessageComponent,
  MessageComponentActionRow,
  MessageComponentButton,
  MessageComponentCollapsible,
  MessageComponentCollapsibleItem,
  MessageComponentContainer,
  MessageComponentFile,
  MessageComponentMediaGallery,
  MessageComponentMenuItem,
  MessageComponentOverflowMenu,
  MessageComponentSection,
  MessageComponentSelectMenu,
  MessageComponentSeparator,
  MessageComponentThumbnail,
} from "@/lib/message/schema";
import { colorToHex } from "@/tools/common/utils/color";
import { cn } from "@/lib/utils";
import { ChevronDownIcon } from "lucide-react";
import MessagePreviewLink from "./MessagePreviewLink";
import Twemoji from "../common/Twemoji";
import MessagePreviewMarkup from "./MessagePreviewMarkup";

/** Resolves `attachment://<name>` media to the uploaded asset, other URLs pass through. */
export const AttachmentUrlContext = createContext<Map<string, string>>(
  new Map()
);

// Lets the buttons and select menus of a preview be used, like in the results
// of a test. Without it they only show.
export const PreviewComponentActionsContext = createContext<{
  onClick(component: { flow_source_id: string }): void;
  onSelect(selectMenu: MessageComponentSelectMenu): void;
  disabled: boolean;
} | null>(null);

function useMediaUrl(url: string): string {
  const attachments = useContext(AttachmentUrlContext);
  if (!url.startsWith(ATTACHMENT_PREFIX)) return url;
  return attachments.get(url.slice(ATTACHMENT_PREFIX.length)) ?? "";
}

// Kept at module level, react-twemoji re-parses its children whenever the options object changes.
const buttonEmojiOptions = { className: "discord-button-emoji" };

const buttonColors = {
  1: "discord-button-primary",
  2: "discord-button-secondary",
  3: "discord-button-success",
  4: "discord-button-destructive",
  5: "discord-button-secondary",
};

function ComponentEmoji({
  emoji,
}: {
  emoji: NonNullable<MessageComponentButton["emoji"]>;
}) {
  if (emoji.id) {
    return (
      <img
        src={discordEmojiUrl(emoji.id, emoji.animated)}
        alt=""
        className="discord-button-emoji"
      />
    );
  }

  return <Twemoji options={buttonEmojiOptions}>{emoji.name}</Twemoji>;
}

function LaunchIcon() {
  return (
    <svg
      className="discord-button-launch"
      aria-hidden="true"
      width="16"
      height="16"
      viewBox="0 0 24 24"
    >
      <path
        fill="currentColor"
        d="M10 5V3H5.375C4.06519 3 3 4.06519 3 5.375V18.625C3 19.936 4.06519 21 5.375 21H18.625C19.936 21 21 19.936 21 18.625V14H19V19H5V5H10Z"
      ></path>
      <path
        fill="currentColor"
        d="M21 2.99902H14V4.99902H17.586L9.29297 13.292L10.707 14.706L19 6.41302V9.99902H21V2.99902Z"
      ></path>
    </svg>
  );
}

function PreviewButton({ button }: { button: MessageComponentButton }) {
  const actions = useContext(PreviewComponentActionsContext);

  const content = (
    <>
      {button.emoji && <ComponentEmoji emoji={button.emoji} />}
      <span>{button.label}</span>
    </>
  );

  const className = cn(
    "discord-button discord-button-hoverable",
    buttonColors[button.style],
    button.disabled && "discord-button-disabled"
  );

  if (button.style === 5) {
    return (
      <MessagePreviewLink className={className} href={button.url}>
        {content}
        <LaunchIcon />
      </MessagePreviewLink>
    );
  }

  if (actions && !button.disabled) {
    return (
      <button
        type="button"
        className={cn(className, actions.disabled && "opacity-60")}
        disabled={actions.disabled}
        onClick={() => actions.onClick(button)}
      >
        {content}
      </button>
    );
  }

  return <div className={className}>{content}</div>;
}

function PreviewMenuItem({
  item,
  onPick,
}: {
  item: MessageComponentMenuItem;
  onPick: () => void;
}) {
  const actions = useContext(PreviewComponentActionsContext);

  const className = cn(
    "discord-overflow-menu-item",
    item.style === 2 && "discord-overflow-menu-item-danger",
    item.disabled && "discord-overflow-menu-item-disabled"
  );
  const content = (
    <>
      {item.emoji && <ComponentEmoji emoji={item.emoji} />}
      <span className="discord-overflow-menu-item-text">
        <span>{item.label}</span>
        {item.description && (
          <span className="discord-overflow-menu-item-description">
            {item.description}
          </span>
        )}
      </span>
    </>
  );

  if (item.style === 3) {
    return (
      <MessagePreviewLink className={className} href={item.url ?? ""}>
        {content}
        <LaunchIcon />
      </MessagePreviewLink>
    );
  }

  const usable = actions && !item.disabled;
  return (
    <button
      type="button"
      className={cn(className, usable && actions.disabled && "opacity-60")}
      disabled={!usable || actions.disabled}
      onClick={() => {
        onPick();
        actions?.onClick(item);
      }}
    >
      {content}
    </button>
  );
}

/**
 * A "..." button that opens the menu below it, closed again by picking an item.
 * The menu is portaled, so the preview's overflow doesn't cut it off.
 */
function PreviewOverflowMenu({
  menu,
  align = "start",
}: {
  menu: MessageComponentOverflowMenu;
  // An accessory sits at the right edge, so its menu opens to the left.
  align?: "start" | "end";
}) {
  const [open, setOpen] = useState(false);
  const [lightTheme, setLightTheme] = useState(false);

  return (
    <PopoverPrimitive.Root open={open} onOpenChange={setOpen}>
      <PopoverPrimitive.Trigger asChild>
        <button
          type="button"
          aria-label="More options"
          className="discord-button discord-button-hoverable discord-button-secondary discord-overflow-menu-button"
          onPointerDown={(e) =>
            setLightTheme(!!e.currentTarget.closest(".discord-light-theme"))
          }
        >
          <svg aria-hidden="true" width="20" height="20" viewBox="0 0 24 24">
            <path
              fill="currentColor"
              d="M4 14a2 2 0 1 0 0-4 2 2 0 0 0 0 4ZM12 14a2 2 0 1 0 0-4 2 2 0 0 0 0 4ZM20 14a2 2 0 1 0 0-4 2 2 0 0 0 0 4Z"
            />
          </svg>
        </button>
      </PopoverPrimitive.Trigger>
      <PopoverPrimitive.Portal>
        <PopoverPrimitive.Content
          align={align}
          sideOffset={4}
          collisionPadding={8}
          className={cn("z-50", lightTheme && "discord-light-theme")}
        >
          <div className="discord-overflow-menu-popout">
            {menu.groups.map((group) => (
              <div key={group.id} className="discord-overflow-menu-group">
                {group.label && (
                  <div className="discord-overflow-menu-group-label">
                    {group.label}
                  </div>
                )}
                {group.components.map((item) => (
                  <PreviewMenuItem
                    key={item.id}
                    item={item}
                    onPick={() => setOpen(false)}
                  />
                ))}
              </div>
            ))}
          </div>
        </PopoverPrimitive.Content>
      </PopoverPrimitive.Portal>
    </PopoverPrimitive.Root>
  );
}

function PreviewSelectMenu({
  selectMenu,
}: {
  selectMenu: MessageComponentSelectMenu;
}) {
  const actions = useContext(PreviewComponentActionsContext);
  const usable = actions && !selectMenu.disabled;

  return (
    <div
      className={cn(
        "discord-select-menu discord-select-menu-hoverable",
        selectMenu.disabled && "discord-select-menu-disabled",
        usable && "cursor-pointer",
        usable && actions.disabled && "opacity-60 pointer-events-none"
      )}
      role={usable ? "button" : undefined}
      onClick={usable ? () => actions.onSelect(selectMenu) : undefined}
    >
      <span className="discord-select-menu-placeholder">
        {selectMenu.placeholder || "Make a selection"}
      </span>
      <svg
        className="discord-select-menu-icon"
        aria-hidden="true"
        role="img"
        width="24"
        height="24"
        viewBox="0 0 24 24"
      >
        <path
          fill="currentColor"
          d="M16.59 8.59003L12 13.17L7.41 8.59003L6 10L12 16L18 10L16.59 8.59003Z"
        ></path>
      </svg>
    </div>
  );
}

function PreviewActionRow({ row }: { row: MessageComponentActionRow }) {
  return (
    <div className="discord-action-row">
      {row.components.map((component) =>
        component.type === 2 ? (
          <PreviewButton key={component.id} button={component} />
        ) : component.type === 25 ? (
          <PreviewOverflowMenu key={component.id} menu={component} />
        ) : (
          <PreviewSelectMenu key={component.id} selectMenu={component} />
        )
      )}
    </div>
  );
}

/** Blurs its content until it is clicked, the way Discord hides a spoiler. */
function Spoiler({
  spoiler,
  children,
}: {
  spoiler?: boolean;
  children: ReactNode;
}) {
  const [revealed, setRevealed] = useState(false);

  if (!spoiler || revealed) return <>{children}</>;

  return (
    <button
      type="button"
      className="discord-component-spoiler"
      aria-label="Reveal spoiler"
      onClick={() => setRevealed(true)}
    >
      {children}
      <span className="discord-component-spoiler-label">Spoiler</span>
    </button>
  );
}

function PreviewThumbnail({
  thumbnail,
}: {
  thumbnail: MessageComponentThumbnail;
}) {
  const url = useMediaUrl(thumbnail.media.url);
  if (!url) return null;

  return (
    <Spoiler spoiler={thumbnail.spoiler}>
      <img
        src={url}
        alt={thumbnail.description ?? ""}
        className="discord-component-thumbnail"
        data-size={thumbnail.size ?? 0}
      />
    </Spoiler>
  );
}

function PreviewSection({ section }: { section: MessageComponentSection }) {
  return (
    <div className="discord-component-section">
      <div className="discord-component-section-content">
        {section.components.map((component) => (
          <MessagePreviewMarkup
            key={component.id}
            content={component.content}
          />
        ))}
      </div>
      {/* The editor leaves the accessory out while it is being picked. */}
      {section.accessory && (
        <div className="discord-component-section-accessory">
          {section.accessory.type === 11 ? (
            <PreviewThumbnail thumbnail={section.accessory} />
          ) : section.accessory.type === 25 ? (
            <PreviewOverflowMenu menu={section.accessory} align="end" />
          ) : (
            <PreviewButton button={section.accessory} />
          )}
        </div>
      )}
    </div>
  );
}

/** How many columns fill evenly, so a row is never left half empty. */
function galleryColumns(count: number): number {
  if (count === 1) return 1;
  if (count === 2 || count === 4) return 2;
  return 3;
}

function PreviewGalleryItem({
  item,
}: {
  item: MessageComponentMediaGallery["items"][number];
}) {
  const url = useMediaUrl(item.media.url);
  if (!url) return null;

  return (
    <Spoiler spoiler={item.spoiler}>
      <img
        src={url}
        alt={item.description ?? ""}
        className="discord-component-gallery-item"
      />
    </Spoiler>
  );
}

/**
 * A simplified gallery: Discord sizes items by their count and aspect ratio,
 * this lays them out in an even grid of up to three columns.
 */
function PreviewMediaGallery({
  gallery,
}: {
  gallery: MessageComponentMediaGallery;
}) {
  const items = gallery.items.filter((item) => item.media.url);
  if (!items.length) return null;

  return (
    <div
      className={cn(
        "discord-component-gallery",
        items.length === 1 && "discord-component-gallery-single"
      )}
      style={{
        gridTemplateColumns: `repeat(${galleryColumns(items.length)}, 1fr)`,
      }}
    >
      {items.map((item) => (
        <PreviewGalleryItem key={item.id} item={item} />
      ))}
    </div>
  );
}

function fileName(url: string): string {
  if (url.startsWith(ATTACHMENT_PREFIX)) {
    return url.slice(ATTACHMENT_PREFIX.length) || "file";
  }

  try {
    const path = new URL(url).pathname;
    return decodeURIComponent(path.slice(path.lastIndexOf("/") + 1)) || "file";
  } catch {
    return url || "file";
  }
}

function PreviewFile({ file }: { file: MessageComponentFile }) {
  return (
    <Spoiler spoiler={file.spoiler}>
      <div className="discord-component-file">
        <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
          <path
            fill="currentColor"
            d="M13 2H6C4.9 2 4 2.9 4 4V20C4 21.1 4.9 22 6 22H18C19.1 22 20 21.1 20 20V9L13 2ZM13 10V3.5L18.5 10H13Z"
          ></path>
        </svg>
        <span>{fileName(file.file.url)}</span>
      </div>
    </Spoiler>
  );
}

function PreviewSeparator({
  separator,
}: {
  separator: MessageComponentSeparator;
}) {
  return (
    <div
      className={cn(
        "discord-component-separator",
        separator.spacing === 2 && "discord-component-separator-large"
      )}
    >
      {separator.divider && <div className="discord-component-divider" />}
    </div>
  );
}

function PreviewContainer({
  container,
}: {
  container: MessageComponentContainer;
}) {
  // The card stays crisp and its contents are what a spoiler hides.
  return (
    <div
      className="discord-component-container"
      style={{
        borderLeftColor: colorToHex(container.accent_color, "#4e5058"),
      }}
    >
      <Spoiler spoiler={container.spoiler}>
        <MessagePreviewComponents components={container.components} />
      </Spoiler>
    </div>
  );
}

function PreviewCollapsibleItem({
  item,
}: {
  item: MessageComponentCollapsibleItem;
}) {
  const [open, setOpen] = useState(item.expanded ?? false);

  return (
    <div className="discord-component-collapsible-item">
      <button
        type="button"
        className="discord-component-collapsible-header"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        <div className="discord-component-collapsible-text">
          <div className="discord-component-collapsible-label">
            {item.label}
          </div>
          {item.description && (
            <div className="discord-component-collapsible-description">
              {item.description}
            </div>
          )}
        </div>
        <ChevronDownIcon
          className={cn(
            "discord-component-collapsible-chevron",
            open && "discord-component-collapsible-chevron-open"
          )}
          aria-hidden="true"
        />
      </button>
      {open && (
        <div className="discord-component-collapsible-content">
          <MessagePreviewComponents components={item.components} />
        </div>
      )}
    </div>
  );
}

function PreviewCollapsible({
  collapsible,
}: {
  collapsible: MessageComponentCollapsible;
}) {
  return (
    <div className="discord-component-collapsible">
      {collapsible.items.map((item) => (
        // A new key when Expanded changes starts the item over in its new state.
        <PreviewCollapsibleItem
          key={`${item.id}:${!!item.expanded}`}
          item={item}
        />
      ))}
    </div>
  );
}

function PreviewComponent({ component }: { component: MessageComponent }) {
  switch (component.type) {
    case 1:
      return <PreviewActionRow row={component} />;
    case 9:
      return <PreviewSection section={component} />;
    case 10:
      return <MessagePreviewMarkup content={component.content} />;
    case 12:
      return <PreviewMediaGallery gallery={component} />;
    case 13:
      return <PreviewFile file={component} />;
    case 14:
      return <PreviewSeparator separator={component} />;
    case 17:
      return <PreviewContainer container={component} />;
    case 24:
      return <PreviewCollapsible collapsible={component} />;
    default:
      return null;
  }
}

export default function MessagePreviewComponents({
  components,
}: {
  components: MessageComponent[];
}) {
  return (
    <div className="discord-components">
      {components.map((component) => (
        <PreviewComponent key={component.id} component={component} />
      ))}
    </div>
  );
}
