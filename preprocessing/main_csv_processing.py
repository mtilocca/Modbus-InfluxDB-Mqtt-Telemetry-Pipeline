from utils.preprocessing.CsvPreprocessor import ModbusCSVPreProcessor

if __name__ == "__main__":
    csv_path = "../data/Telegraf_modbus_scada.csv"
    output_dir = "/home/mariopc/Desktop/repos/InsiteEdge/go/src/modbusmqtt"

    split = False  # Set to False to generate only 1 full CSV

    processor = ModbusCSVPreProcessor(csv_path, output_dir)
    processor.load_csv()
    processor.preprocess()
    processor.save_output(split=split)