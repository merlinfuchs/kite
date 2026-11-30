import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { AlertTriangleIcon } from "lucide-react";
import { ReactNode, useState } from "react";
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "../ui/form";
import { useForm } from "react-hook-form";
import { useVariableCreateMutation } from "@/lib/api/mutations";
import { toast } from "sonner";
import { setValidationErrors } from "@/lib/form";
import LoadingButton from "../common/LoadingButton";
import { useAppId } from "@/lib/hooks/params";
import { Switch } from "../ui/switch";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "../ui/select";
import { track } from "@/lib/analytics";

export const variableMaxAgeOptions = [
  { value: 300, label: "5 minutes" },
  { value: 900, label: "15 minutes" },
  { value: 1800, label: "30 minutes" },
  { value: 3600, label: "1 hour" },
  { value: 21600, label: "6 hours" },
  { value: 86400, label: "24 hours" },
  { value: 259200, label: "3 days" },
  { value: 604800, label: "7 days" },
  { value: 2592000, label: "30 days" },
  { value: 7776000, label: "90 days" },
] as const;

export const variableMaxAgeUnits = [
  { value: "minutes", label: "Minutes", seconds: 60, max: 525600 },
  { value: "hours", label: "Hours", seconds: 3600, max: 8760 },
  { value: "days", label: "Days", seconds: 86400, max: 365 },
] as const;

export type VariableMaxAgeUnit = (typeof variableMaxAgeUnits)[number]["value"];

export const minVariableMaxAgeSeconds = 60;
export const maxVariableMaxAgeSeconds = 365 * 86400;
export const defaultVariableMaxAgeSeconds = 86400;

export function isPresetVariableMaxAge(seconds: number): boolean {
  return variableMaxAgeOptions.some((o) => o.value === seconds);
}

export function splitVariableMaxAge(seconds: number): {
  amount: number;
  unit: VariableMaxAgeUnit;
} {
  if (!seconds || seconds <= 0) {
    return { amount: 24, unit: "hours" };
  }
  if (seconds % 86400 === 0) {
    return { amount: seconds / 86400, unit: "days" };
  }
  if (seconds % 3600 === 0) {
    return { amount: seconds / 3600, unit: "hours" };
  }
  return {
    amount: Math.max(1, Math.round(seconds / 60)),
    unit: "minutes",
  };
}

export function formatVariableMaxAge(seconds: number): string | null {
  if (!seconds || seconds <= 0) return null;
  const preset = variableMaxAgeOptions.find((o) => o.value === seconds);
  if (preset) return preset.label;
  if (seconds % 86400 === 0) {
    const days = seconds / 86400;
    return `${days} ${days === 1 ? "day" : "days"}`;
  }
  if (seconds % 3600 === 0) {
    const hours = seconds / 3600;
    return `${hours} ${hours === 1 ? "hour" : "hours"}`;
  }
  if (seconds % 60 === 0) {
    const minutes = seconds / 60;
    return `${minutes} ${minutes === 1 ? "minute" : "minutes"}`;
  }
  return `${seconds} seconds`;
}

export function VariableMaxAgeSelect({
  value,
  onChange,
}: {
  value: number;
  onChange: (seconds: number) => void;
}) {
  const initialSplit = splitVariableMaxAge(value);
  const [isCustom, setIsCustom] = useState(
    () => value > 0 && !isPresetVariableMaxAge(value)
  );
  const [customUnit, setCustomUnit] = useState<VariableMaxAgeUnit>(
    initialSplit.unit
  );
  const [customAmount, setCustomAmount] = useState<string>(
    String(initialSplit.amount)
  );

  const externalIsCustom = value > 0 && !isPresetVariableMaxAge(value);
  const showCustom = isCustom || externalIsCustom;

  const unitConfig =
    variableMaxAgeUnits.find((u) => u.value === customUnit) ??
    variableMaxAgeUnits[1];

  function handlePresetChange(selected: string) {
    if (selected === "custom") {
      setIsCustom(true);
      const split = splitVariableMaxAge(value || defaultVariableMaxAgeSeconds);
      setCustomUnit(split.unit);
      setCustomAmount(String(split.amount));
      return;
    }
    setIsCustom(false);
    onChange(Number(selected));
  }

  function applyCustom(amountRaw: string, unit: VariableMaxAgeUnit) {
    const unitInfo =
      variableMaxAgeUnits.find((u) => u.value === unit) ??
      variableMaxAgeUnits[1];
    const parsed = parseInt(amountRaw, 10);
    if (isNaN(parsed) || parsed <= 0) return;
    const clampedSeconds = Math.min(
      maxVariableMaxAgeSeconds,
      Math.max(minVariableMaxAgeSeconds, parsed * unitInfo.seconds)
    );
    onChange(clampedSeconds);
  }

  const selectValue = showCustom
    ? "custom"
    : String(value || defaultVariableMaxAgeSeconds);

  return (
    <div className="space-y-2">
      <Select value={selectValue} onValueChange={handlePresetChange}>
        <FormControl>
          <SelectTrigger>
            <SelectValue placeholder="24 hours" />
          </SelectTrigger>
        </FormControl>
        <SelectContent>
          {variableMaxAgeOptions.map((option) => (
            <SelectItem key={option.value} value={String(option.value)}>
              {option.label}
            </SelectItem>
          ))}
          <SelectItem value="custom">Custom...</SelectItem>
        </SelectContent>
      </Select>
      {showCustom && (
        <div className="flex items-center gap-2">
          <Input
            type="number"
            min={1}
            max={unitConfig.max}
            value={customAmount}
            onChange={(e) => {
              setCustomAmount(e.target.value);
              applyCustom(e.target.value, customUnit);
            }}
            onBlur={() => {
              const parsed = parseInt(customAmount, 10);
              if (isNaN(parsed) || parsed < 1) {
                setCustomAmount("1");
                applyCustom("1", customUnit);
              } else if (parsed > unitConfig.max) {
                const maxStr = String(unitConfig.max);
                setCustomAmount(maxStr);
                applyCustom(maxStr, customUnit);
              }
            }}
            className="w-28"
          />
          <Select
            value={customUnit}
            onValueChange={(newUnit: VariableMaxAgeUnit) => {
              setCustomUnit(newUnit);
              applyCustom(customAmount, newUnit);
            }}
          >
            <SelectTrigger className="flex-1">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {variableMaxAgeUnits.map((u) => (
                <SelectItem key={u.value} value={u.value}>
                  {u.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      )}
    </div>
  );
}

interface FormFields {
  name: string;
  scoped: boolean;
  has_auto_delete: boolean;
  max_age_seconds: number;
}

export default function VariableCreateDialog({
  children,
  onVariableCreated,
}: {
  children: ReactNode;
  onVariableCreated?: (id: string) => void;
}) {
  const [open, setOpen] = useState(false);
  const [confirmOpen, setConfirmOpen] = useState(false);

  const appId = useAppId();

  const createMutation = useVariableCreateMutation(appId);
  const form = useForm<FormFields>({
    defaultValues: {
      name: "",
      scoped: false,
      has_auto_delete: false,
      max_age_seconds: defaultVariableMaxAgeSeconds,
    },
  });

  const hasAutoDelete = form.watch("has_auto_delete");
  const maxAgeSeconds = form.watch("max_age_seconds");
  const maxAgeLabel = formatVariableMaxAge(maxAgeSeconds);

  function createVariable(data: FormFields) {
    if (createMutation.isPending) return;

    const effectiveMaxAge = data.has_auto_delete ? data.max_age_seconds : 0;

    createMutation.mutate(
      {
        name: data.name,
        scoped: data.scoped,
        max_age_seconds: effectiveMaxAge,
      },
      {
        onSuccess(res) {
          if (res.success) {
            track("variable_created", {
              scoped: data.scoped,
              max_age_seconds: effectiveMaxAge,
            });
            toast.success("Variable created.");
            setConfirmOpen(false);
            setOpen(false);

            if (onVariableCreated) {
              onVariableCreated(res.data.id);
            }
          } else {
            setConfirmOpen(false);
            if (res.error.code === "validation_failed") {
              setValidationErrors(form, res.error.data);
            } else {
              toast.error(
                `Failed to create variable: ${res.error.message} (${res.error.code})`
              );
            }
          }
        },
      }
    );
  }

  function onSubmit(data: FormFields) {
    if (createMutation.isPending) return;

    if (data.has_auto_delete && data.max_age_seconds > 0) {
      setConfirmOpen(true);
      return;
    }

    createVariable(data);
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>{children}</DialogTrigger>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Create variable</DialogTitle>
          <DialogDescription>
            Create a new variable of a specific type.
          </DialogDescription>
        </DialogHeader>
        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="grid gap-4">
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Name</FormLabel>
                  <FormControl>
                    <Input type="text" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="scoped"
              render={({ field }) => (
                <FormItem className="flex flex-row items-center justify-between rounded-lg border px-4 py-3">
                  <div className="space-y-0.5">
                    <FormLabel className="text-sm">Scoped</FormLabel>
                    <FormDescription>
                      A scoped variables allows storing multiple values scoped
                      by a specific key.
                    </FormDescription>
                  </div>
                  <FormControl>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                      aria-readonly
                    />
                  </FormControl>
                </FormItem>
              )}
            />
            <div className="rounded-lg border px-4 py-3 space-y-3">
              <FormField
                control={form.control}
                name="has_auto_delete"
                render={({ field }) => (
                  <FormItem className="flex flex-row items-center justify-between space-y-0">
                    <div className="space-y-0.5">
                      <FormLabel className="text-sm">
                        Auto-delete stored value
                      </FormLabel>
                      <FormDescription>
                        Automatically delete each stored value after it
                        hasn&apos;t been updated for a set duration.
                      </FormDescription>
                    </div>
                    <FormControl>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                        aria-readonly
                      />
                    </FormControl>
                  </FormItem>
                )}
              />
              {hasAutoDelete && (
                <div className="space-y-3 border-t pt-3">
                  <Alert variant="destructive">
                    <AlertTriangleIcon className="h-4 w-4" />
                    <AlertTitle>Destructive setting</AlertTitle>
                    <AlertDescription>
                      Stored values will be permanently deleted {maxAgeLabel}{" "}
                      after their last update. This action can and will cause
                      irreversible data loss.
                    </AlertDescription>
                  </Alert>
                  <FormField
                    control={form.control}
                    name="max_age_seconds"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>Delete after</FormLabel>
                        <VariableMaxAgeSelect
                          value={field.value || defaultVariableMaxAgeSeconds}
                          onChange={field.onChange}
                        />
                        <FormDescription>
                          Delete each stored value after it hasn&apos;t been
                          updated for this long (1 minute to 365 days).
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              )}
            </div>
            <DialogFooter>
              <LoadingButton type="submit" loading={createMutation.isPending}>
                Create variable
              </LoadingButton>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
      <AlertDialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              Enable auto-deletion of stored values?
            </AlertDialogTitle>
            <AlertDialogDescription>
              Auto-deleting stored values is a destructive action. Any stored
              value that hasn&apos;t been updated for{" "}
              <span className="font-semibold text-foreground">
                {maxAgeLabel}
              </span>{" "}
              can and will be permanently deleted and cannot be recovered.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel onClick={() => setConfirmOpen(false)}>
              Cancel
            </AlertDialogCancel>
            <Button
              type="button"
              variant="destructive"
              onClick={() => createVariable(form.getValues())}
            >
              Confirm
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Dialog>
  );
}
