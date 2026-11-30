import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Input } from "../ui/input";
import { useForm } from "react-hook-form";
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "../ui/form";
import { useCallback, useEffect } from "react";
import { useVariable } from "@/lib/hooks/api";
import { useVariableUpdateMutation } from "@/lib/api/mutations";
import { useAppId, useVariableId } from "@/lib/hooks/params";
import { toast } from "sonner";
import { setValidationErrors } from "@/lib/form";
import ConfirmDialog from "../common/ConfirmDialog";
import { Switch } from "../ui/switch";
import {
  defaultVariableMaxAgeSeconds,
  formatVariableMaxAge,
  VariableMaxAgeSelect,
} from "./VariableCreateDialog";
import { AlertTriangleIcon } from "lucide-react";

interface FormFields {
  name: string;
  scoped: boolean;
  has_auto_delete: boolean;
  max_age_seconds: number;
}

export default function VariableSettingsCore() {
  const variable = useVariable();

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

  useEffect(() => {
    if (variable) {
      form.reset({
        name: variable.name,
        scoped: variable.scoped,
        has_auto_delete: (variable.max_age_seconds ?? 0) > 0,
        max_age_seconds:
          (variable.max_age_seconds ?? 0) > 0
            ? variable.max_age_seconds
            : defaultVariableMaxAgeSeconds,
      });
    }
  }, [variable, form]);

  const updateMutation = useVariableUpdateMutation(useAppId(), useVariableId());

  const saveSettings = useCallback(() => {
    const data = form.getValues();

    updateMutation.mutate(
      {
        name: data.name,
        scoped: data.scoped,
        max_age_seconds: data.has_auto_delete ? data.max_age_seconds : 0,
      },
      {
        onSuccess(res) {
          if (res.success) {
            toast.success("Settings saved.");
          } else {
            if (res.error.code === "validation_failed") {
              setValidationErrors(form, res.error.data);
            } else {
              toast.error(
                `Failed to update app: ${res.error.message} (${res.error.code})`
              );
            }
          }
        },
      }
    );
  }, [form, updateMutation]);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Variable settings</CardTitle>
        <CardDescription>
          Configure how your app appears to users in Discord and Kite.
        </CardDescription>
      </CardHeader>
      <Form {...form}>
        <form className="grid gap-4">
          <CardContent className="space-y-5">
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
                      A scoped variable allows storing multiple values scoped by
                      a specific key. This can be useful for storing
                      user-specific data.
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
                          key={`${variable?.id}-${variable?.max_age_seconds}`}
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
          </CardContent>

          <CardFooter className="border-t px-6 py-4">
            <ConfirmDialog
              title="Are you sure that you want to update the variable settings?"
              description={
                hasAutoDelete
                  ? `Auto-deleting stored values is a destructive action. Any stored value not updated for ${maxAgeLabel} (including existing values already older than ${maxAgeLabel}) can and will be permanently deleted and cannot be undone.`
                  : "Changing if the variable is scoped or not will delete all associated data and cannot be undone."
              }
              onConfirm={saveSettings}
            >
              <Button type="button">Save settings</Button>
            </ConfirmDialog>
          </CardFooter>
        </form>
      </Form>
    </Card>
  );
}
