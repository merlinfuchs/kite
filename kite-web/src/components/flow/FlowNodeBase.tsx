import { NodeProps } from "@/lib/flow/dataSchema";
import { ReactNode, useContext, useEffect } from "react";
import { useUpdateNodeInternals } from "@xyflow/react";
import { errorColor, primaryColor, useNodeValues } from "@/lib/flow/nodes";
import { useMissingIntegrations } from "@/lib/integrations/hooks";
import FlowNodeMarkers from "./FlowNodeMarkers";
import DynamicIcon from "../icons/DynamicIcon";
import { AppIntegrationEnableButton } from "../app/AppIntegrationList";
import { FlowReadOnlyContext, useChangedByAI } from "@/lib/flow/context";

interface Props extends NodeProps {
  title?: string;
  description?: string;
  children: ReactNode;
  highlight?: boolean;
  showConnectedMarker?: boolean;
  color?: string;
  icon?: string;
  showId?: boolean;
}

export default function FlowNodeBase(props: Props) {
  const {
    color: defaultColor,
    icon: defaultIcon,
    defaultTitle,
    defaultDescription,
  } = useNodeValues(props.type);

  const color = props.color || defaultColor;
  const icon = props.icon || defaultIcon;
  const changedByAI = useChangedByAI(props.id);
  const missingIntegrations = useMissingIntegrations(props.type);
  const readOnly = useContext(FlowReadOnlyContext);
  const isCompact = !!props.data.compact;
  const updateNodeInternals = useUpdateNodeInternals();

  useEffect(() => {
    updateNodeInternals(props.id);
  }, [isCompact, props.id, updateNodeInternals]);

  const title = props.title || props.data.custom_label || defaultTitle;
  const description = props.description || defaultDescription;

  return (
    <div
      className={
        isCompact
          ? "w-16 h-16 flex justify-center items-center shadow-md rounded bg-muted border-2 relative cursor-grab group"
          : "pl-2.5 pr-4 py-2.5 shadow-md rounded bg-muted border-2 relative max-w-sm min-w-32 cursor-grab group"
      }
      style={{
        borderColor: props.selected
          ? primaryColor
          : missingIntegrations.length > 0
          ? errorColor
          : props.highlight
          ? color
          : undefined,
        boxShadow: changedByAI ? `0 0 0 4px ${primaryColor}66` : undefined,
      }}
    >
      {isCompact ? (
        <div className="pointer-events-none text-xs font-medium text-foreground absolute -top-8 left-1/2 -translate-x-1/2 whitespace-nowrap bg-popover border border-border shadow-md rounded px-2 py-0.5 hidden group-hover:block z-10">
          {title}
          {props.showId ? ` (${props.id})` : ""}
        </div>
      ) : (
        props.showId && (
          <div className="text-[9px] font-light text-foreground/90 absolute -top-6 right-0 bg-muted rounded-[3px] px-1 py-0.5 max-w-xs truncate hidden group-hover:block">
            {props.id}
          </div>
        )
      )}

      {isCompact ? (
        <div
          className="rounded-md w-10 h-10 flex justify-center items-center flex-none"
          style={{ backgroundColor: color }}
        >
          <DynamicIcon name={icon as any} className="h-6 w-6 text-white" />
        </div>
      ) : (
        <div className="flex items-start space-x-3">
          <div
            className="rounded-md w-8 h-8 flex justify-center items-center flex-none"
            style={{ backgroundColor: color }}
          >
            <DynamicIcon name={icon as any} className="h-5 w-5 text-white" />
          </div>
          <div className="overflow-hidden">
            <div className="text-sm font-medium text-foreground leading-5 mb-1 truncate">
              {title}
            </div>
            <div className="text-xs text-muted-foreground">{description}</div>
          </div>
        </div>
      )}

      {props.children}

      {!isCompact && missingIntegrations.length > 0 && (
        <div className="text-xs text-red-600 dark:text-red-400 mt-2">
          {missingIntegrations.map((i) => i.name).join(", ")}{" "}
          {missingIntegrations.length === 1 ? "isn't" : "aren't"} enabled.
          {!readOnly &&
            missingIntegrations.map((integration) => (
              // Clicks would otherwise also open the block's settings, even
              // from the dialog, as React passes them up through portals.
              <span
                key={integration.id}
                className="nodrag ml-1"
                onClick={(e) => e.stopPropagation()}
                onDoubleClick={(e) => e.stopPropagation()}
              >
                <AppIntegrationEnableButton
                  integration={integration}
                  variant="link"
                  label={
                    missingIntegrations.length === 1
                      ? "Enable it"
                      : `Enable ${integration.name}`
                  }
                />
              </span>
            ))}
        </div>
      )}

      {!readOnly && <FlowNodeMarkers {...props} />}
    </div>
  );
}
