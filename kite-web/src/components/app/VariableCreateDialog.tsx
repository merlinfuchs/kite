import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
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
import { track } from "@/lib/analytics";

interface FormFields {
  name: string;
  scoped: boolean;
  has_default_value: boolean;
  default_value: string;
}

export default function VariableCreateDialog({
  children,
  onVariableCreated,
}: {
  children: ReactNode;
  onVariableCreated?: (id: string) => void;
}) {
  const [open, setOpen] = useState(false);

  const appId = useAppId();

  const createMutation = useVariableCreateMutation(appId);
  const form = useForm<FormFields>({
    defaultValues: {
      name: "",
      scoped: false,
      has_default_value: false,
      default_value: "",
    },
  });

  const hasDefaultValue = form.watch("has_default_value");

  function onSubmit(data: FormFields) {
    if (createMutation.isPending) return;

    createMutation.mutate(
      {
        name: data.name,
        scoped: data.scoped,
        default_value: data.has_default_value ? data.default_value : null,
      },
      {
        onSuccess(res) {
          if (res.success) {
            track("variable_created", {
              scoped: data.scoped,
              has_default_value: data.has_default_value,
            });
            toast.success("Variable created.");
            setOpen(false);

            if (onVariableCreated) {
              onVariableCreated(res.data.id);
            }
          } else {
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
                name="has_default_value"
                render={({ field }) => (
                  <FormItem className="flex flex-row items-center justify-between space-y-0">
                    <div className="space-y-0.5">
                      <FormLabel className="text-sm">Default value</FormLabel>
                      <FormDescription>
                        Use a fallback value when no runtime value exists.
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
              {hasDefaultValue && (
                <div className="border-t pt-3">
                  <FormField
                    control={form.control}
                    name="default_value"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>Default value</FormLabel>
                        <FormControl>
                          <Input type="text" {...field} />
                        </FormControl>
                        <FormDescription>
                          Used when no stored value exists for the current
                          scope.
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
    </Dialog>
  );
}
