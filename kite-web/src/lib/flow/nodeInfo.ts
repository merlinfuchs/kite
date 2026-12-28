import { resultJsonSchema, toJsonSchema } from "./catalog";
import { inlineTypeJsonSchema, JsonSchema } from "./expressionTypes";
import { getNodeCreditsCost, getNodeValues } from "./nodes";

export type NodeInfo = {
  title: string;
  description: string;
  color: string;
  icon: string;
  dataSchema: JsonSchema | null;
  resultSchema: JsonSchema | null;
  dataFields: string[];
  creditsCost: number | null;
};

// Info about a block shown by the docs.
export function getNodeInfo(nodeType: string): NodeInfo {
  const values = getNodeValues(nodeType);
  let dataSchema: JsonSchema | null = null;
  if (values.dataSchema) {
    dataSchema = toJsonSchema(values.dataSchema);
    const schemaObj = dataSchema as {
      properties?: Record<string, unknown>;
      required?: string[];
    };
    delete schemaObj.properties?.compact;
    if (schemaObj.required) {
      schemaObj.required = schemaObj.required.filter(
        (name) => name !== "compact"
      );
    }
  }

  return {
    title: values.defaultTitle,
    description: values.defaultDescription,
    color: values.color,
    icon: values.icon,
    dataSchema,
    resultSchema: values.result
      ? resultJsonSchema(values.result, inlineTypeJsonSchema)
      : null,
    dataFields: values.dataFields,
    creditsCost: getNodeCreditsCost(values, {}) ?? null,
  };
}
