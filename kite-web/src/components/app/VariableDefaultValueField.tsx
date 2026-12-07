import { Control, useWatch } from "react-hook-form";
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "../ui/form";
import { Input } from "../ui/input";
import { Switch } from "../ui/switch";

// The fields of the forms that create a variable and change its settings.
export interface VariableFormFields {
  name: string;
  scoped: boolean;
  has_default_value: boolean;
  default_value: string;
}

export default function VariableDefaultValueField({
  control,
}: {
  control: Control<VariableFormFields>;
}) {
  const hasDefaultValue = useWatch({ control, name: "has_default_value" });

  return (
    <div className="rounded-lg border px-4 py-3 space-y-3">
      <FormField
        control={control}
        name="has_default_value"
        render={({ field }) => (
          <FormItem className="flex flex-row items-center justify-between space-y-0">
            <div className="space-y-0.5">
              <FormLabel className="text-sm">Default value</FormLabel>
              <FormDescription>
                Flows get this value when nothing is stored.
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
            control={control}
            name="default_value"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Default value</FormLabel>
                <FormControl>
                  <Input type="text" {...field} />
                </FormControl>
                <FormDescription>
                  Text, like 0. Increment and append start from it.
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
        </div>
      )}
    </div>
  );
}
