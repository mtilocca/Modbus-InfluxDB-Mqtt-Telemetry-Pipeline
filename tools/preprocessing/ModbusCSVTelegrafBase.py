import pandas as pd
from collections import defaultdict
import os

class ModbusCSVBase:
    def __init__(self, csv_path:str, base_register:int=40001):
        self.csv_path = csv_path
        self.base_register = base_register
        self.df = None
        self.processed_df = pd.DataFrame()
        self.name_counter = defaultdict(int)

    def load_csv(self) -> None:
        if not os.path.isfile(self.csv_path):
            raise FileNotFoundError(f"CSV file not found: {self.csv_path}")
        try:
            self.df = pd.read_csv(self.csv_path)
            self.df.ffill(inplace=True)
            print(f"[✓] Loaded CSV: {self.csv_path}")
        except Exception as e:
            raise ValueError(f"Error reading CSV file: {e}")

    def unique_name(self, name: str) -> str:
        name = name.replace(" ", "_").lower()
        if name == "-" or name == "":
            return None
        self.name_counter[name] += 1
        return f"{name}_{self.name_counter[name]}"

    def parse_registers(self) -> None:
        if self.df is None:
            raise RuntimeError("CSV data not loaded. Call load_csv() first.")

        processed = []
        i = 0
        while i < len(self.df):
            row = self.df.iloc[i]
            next_row = self.df.iloc[i + 1] if (i + 1) < len(self.df) else None

            try:
                reg = int(row["Register"])
            except:
                i += 2
                continue

            base_address = reg - self.base_register
            desc_high = str(row["Description"]).strip()

            # Safe conversion for scale_high
            scale_high = row.get("Scale", 1)
            try:
                scale_high = float(scale_high)
            except (ValueError, TypeError):
                scale_high = 1

            desc_low = ""
            scale_low = 1
            if next_row is not None:
                desc_low = str(next_row["Description"]).strip()
                scale_low = next_row.get("Scale", 1)
                try:
                    scale_low = float(scale_low)
                except (ValueError, TypeError):
                    scale_low = 1

            if desc_high and desc_low and desc_high != desc_low:
                if desc_high != '-':
                    processed.append({
                        "name": self.unique_name(desc_high),
                        "address": base_address,
                        "type": "int16",
                        "scale": scale_high
                    })
                if desc_low != '-':
                    processed.append({
                        "name": self.unique_name(desc_low),
                        "address": base_address + 1,
                        "type": "int16",
                        "scale": scale_low
                    })
            elif desc_high and desc_high != '-':
                processed.append({
                    "name": self.unique_name(desc_high),
                    "address": base_address,
                    "type": "float32",
                    "scale": scale_high
                })

            i += 2

        self.processed_df = pd.DataFrame(processed)
        
    def get_dataframe(self) -> pd.DataFrame:
        return self.processed_df