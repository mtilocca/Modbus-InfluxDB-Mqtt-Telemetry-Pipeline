# generate_filtered_map.py

import pandas as pd
import re
import argparse
import os

def extract_usage_rules(input_map_path):
    input_map = pd.read_csv(input_map_path)
    used_variables = set(input_map.columns)

    usage_rules = {}
    for var in used_variables:
        match = re.match(r"^(.*)_([0-9]+)$", var)
        if match:
            base_prefix = match.group(1)
            index = int(match.group(2))
            if base_prefix not in usage_rules:
                usage_rules[base_prefix] = set()
            usage_rules[base_prefix].add(index)

    return usage_rules

def is_variable_used(name, usage_rules):
    match = re.match(r"^(.*)_([0-9]+)$", name)
    if not match:
        return True  # keep if no numeric suffix
    base_prefix = match.group(1)
    index = int(match.group(2))
    if base_prefix in usage_rules:
        return index in usage_rules[base_prefix]
    return True  # keep if base not found in rules

def filter_modbus_map(full_map_path, input_map_path, output_path):
    full_df = pd.read_csv(full_map_path)
    usage_rules = extract_usage_rules(input_map_path)
    filtered_df = full_df[full_df["name"].apply(lambda n: is_variable_used(n, usage_rules))].reset_index(drop=True)
    filtered_df.to_csv(output_path, index=False)
    print(f"[✓] Filtered Modbus map saved to: {output_path}")

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Filter Modbus map using input map usage rules.")
    parser.add_argument("--full_map", required=True, help="full_modbus_map.csv")
    parser.add_argument("--input_map", required=True, help="input_map.csv")
    parser.add_argument("--output", default="filtered_modbus_map.csv", help="Output CSV path")
    args = parser.parse_args()

    filter_modbus_map(args.full_map, args.input_map, args.output)
