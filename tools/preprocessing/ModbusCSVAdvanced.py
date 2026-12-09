from collections import defaultdict
from ModbusCSVTelegrafBase import ModbusCSVBase
import pandas as pd

class ModbusCSVRTUDecoder(ModbusCSVBase):
    def parse_registers(self) -> None:
        if self.df is None:
            raise RuntimeError("CSV not loaded")

        counter = defaultdict(int)
        processed = []
        i = 0
        while i < len(self.df):
            row = self.df.iloc[i]
            next_row = self.df.iloc[i + 1] if (i + 1) < len(self.df) else None

            try:
                reg = int(row['Register'])
            except:
                i += 2
                continue

            base_address = reg - self.base_register
            desc_high = str(row['Description']).strip() if not pd.isna(row['Description']) else ''
            scale_high = float(row["Scale"]) if "Scale" in row and pd.notna(row["Scale"]) else 1

            desc_low = ""
            scale_low = 1
            if next_row is not None:
                desc_low = str(next_row["Description"]).strip() if not pd.isna(next_row["Description"]) else ''
                scale_low = float(next_row["Scale"]) if "Scale" in next_row and pd.notna(next_row["Scale"]) else 1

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