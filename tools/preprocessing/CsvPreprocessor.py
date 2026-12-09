import os
from ModbusCSVTelegrafBase import ModbusCSVBase
import pandas as pd

class ModbusCSVPreProcessor:
    def __init__(self, csv_path: str, output_dir: str, base_register: int = 40001):
        self.csv_path = csv_path
        self.output_dir = output_dir
        self.base_register = base_register
        self.parser = ModbusCSVBase(csv_path, base_register)

    def load_csv(self) -> None:
        self.parser.load_csv()

    def preprocess(self) -> None:
        self.parser.parse_registers()

    def save_output(self, split: bool = True, max_registers: int = 750) -> None:
        df = self.parser.get_dataframe().sort_values("address").reset_index(drop=True)

        if not split:
            out_path = os.path.join(self.output_dir, "full_modbus_map.csv")
            df.to_csv(out_path, index=False)
            print(f"[✓] Saved full register map to {out_path}")
            return

        current_chunk = []
        current_count = 0
        chunk_index = 1

        def flush_chunk():
            nonlocal current_chunk, chunk_index
            if current_chunk:
                chunk_df = pd.DataFrame(current_chunk)
                out_path = os.path.join(self.output_dir, f"segment{chunk_index}.csv")
                chunk_df.to_csv(out_path, index=False)
                print(f"[✓] Saved {len(chunk_df)} rows to {out_path}")
                chunk_index += 1
                current_chunk = []

        i = 0
        while i < len(df):
            row = df.iloc[i]
            reg_size = 2 if row["type"] == "float32" else 1

            if current_count + reg_size > max_registers:
                flush_chunk()
                current_count = 0

            current_chunk.append(row)
            current_count += reg_size
            i += 1

        flush_chunk()
