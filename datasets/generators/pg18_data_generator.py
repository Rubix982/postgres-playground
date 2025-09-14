#!/usr/bin/env python3
"""
PostgreSQL 18 Playground Data Generator

Generates realistic test data for exploring PostgreSQL 18 features:
- Virtual vs stored generated columns
- Async I/O performance testing
- WITHOUT OVERLAPS constraints
- Enhanced monitoring data
"""

import argparse
import json
import random
import sys
from datetime import datetime, timedelta
from decimal import Decimal
from typing import Dict, List, Any
import uuid


class PG18DataGenerator:
    """Data generator for PostgreSQL 18 feature testing"""
    
    def __init__(self, seed: int = None):
        if seed:
            random.seed(seed)
    
    def generate_products(self, count: int) -> List[Dict[str, Any]]:
        """Generate e-commerce product data for virtual/stored column testing"""
        categories = ['Electronics', 'Clothing', 'Home', 'Sports', 'Books', 'Toys']
        brands = ['Apple', 'Samsung', 'Nike', 'Sony', 'Dell', 'HP', 'Canon', 'LG']
        
        products = []
        for i in range(count):
            base_price = Decimal(str(round(random.uniform(10.0, 2000.0), 2)))
            tax_rate = Decimal(str(round(random.uniform(0.05, 0.12), 4)))
            discount = Decimal(str(round(random.uniform(0.0, 0.30), 2)))
            
            product = {
                'id': i + 1,
                'name': f"Product {i + 1}",
                'brand': random.choice(brands),
                'category': random.choice(categories),
                'base_price': float(base_price),
                'tax_rate': float(tax_rate),
                'discount_percent': float(discount * 100),
                'weight_kg': round(random.uniform(0.1, 50.0), 2),
                'dimensions_cm': {
                    'length': random.randint(5, 100),
                    'width': random.randint(5, 100), 
                    'height': random.randint(2, 50)
                },
                'stock_quantity': random.randint(0, 1000),
                'created_at': datetime.now() - timedelta(days=random.randint(0, 365))
            }
            products.append(product)
        
        return products
    
    def generate_bookings(self, count: int) -> List[Dict[str, Any]]:
        """Generate room booking data for WITHOUT OVERLAPS constraint testing"""
        room_ids = list(range(101, 201))  # Rooms 101-200
        guest_names = [
            'John Smith', 'Jane Doe', 'Bob Johnson', 'Alice Brown', 'Charlie Wilson',
            'Diana Davis', 'Frank Miller', 'Grace Lee', 'Henry Taylor', 'Ivy Chen'
        ]
        
        bookings = []
        base_date = datetime.now().replace(hour=0, minute=0, second=0, microsecond=0)
        
        for i in range(count):
            room_id = random.choice(room_ids)
            guest_name = random.choice(guest_names)
            
            # Generate non-overlapping time periods
            start_day = random.randint(0, 90)  # Next 90 days
            start_hour = random.randint(8, 20)  # 8 AM to 8 PM
            duration_hours = random.randint(1, 6)  # 1-6 hour bookings
            
            start_time = base_date + timedelta(days=start_day, hours=start_hour)
            end_time = start_time + timedelta(hours=duration_hours)
            
            booking = {
                'id': i + 1,
                'room_id': room_id,
                'guest_name': guest_name,
                'start_time': start_time.isoformat(),
                'end_time': end_time.isoformat(),
                'purpose': random.choice(['Meeting', 'Training', 'Conference', 'Workshop']),
                'capacity': random.randint(2, 20),
                'created_at': datetime.now() - timedelta(days=random.randint(0, 30))
            }
            bookings.append(booking)
        
        return bookings
    
    def generate_user_profiles(self, count: int) -> List[Dict[str, Any]]:
        """Generate user profile data for generated column calculations"""
        first_names = ['John', 'Jane', 'Bob', 'Alice', 'Charlie', 'Diana', 'Frank', 'Grace']
        last_names = ['Smith', 'Johnson', 'Brown', 'Wilson', 'Davis', 'Miller', 'Lee', 'Taylor']
        
        profiles = []
        for i in range(count):
            birth_date = datetime.now() - timedelta(
                days=random.randint(18*365, 80*365)  # Age 18-80
            )
            height_cm = random.randint(150, 200)
            weight_kg = round(random.uniform(50.0, 120.0), 1)
            
            profile = {
                'id': i + 1,
                'username': f"user{i+1}",
                'first_name': random.choice(first_names),
                'last_name': random.choice(last_names),
                'email': f"user{i+1}@example.com",
                'birth_date': birth_date.date().isoformat(),
                'height_cm': height_cm,
                'weight_kg': weight_kg,
                'activity_level': random.choice(['sedentary', 'light', 'moderate', 'active', 'very_active']),
                'created_at': datetime.now() - timedelta(days=random.randint(0, 365))
            }
            profiles.append(profile)
        
        return profiles
    
    def generate_sensor_data(self, count: int) -> List[Dict[str, Any]]:
        """Generate IoT sensor data for time series and virtual column testing"""
        sensor_ids = list(range(1, 21))  # 20 sensors
        locations = ['Building A', 'Building B', 'Building C', 'Warehouse', 'Office']
        
        sensor_data = []
        base_time = datetime.now() - timedelta(hours=24)
        
        for i in range(count):
            sensor_id = random.choice(sensor_ids)
            timestamp = base_time + timedelta(minutes=i * 5)  # Every 5 minutes
            
            # Simulate realistic sensor readings
            temperature = round(random.uniform(18.0, 35.0), 2)
            humidity = round(random.uniform(30.0, 80.0), 2)
            pressure = round(random.uniform(980.0, 1020.0), 2)
            
            reading = {
                'id': i + 1,
                'sensor_id': sensor_id,
                'location': random.choice(locations),
                'temperature_c': temperature,
                'humidity_percent': humidity,
                'pressure_hpa': pressure,
                'battery_level': random.randint(10, 100),
                'timestamp': timestamp.isoformat(),
                'metadata': {
                    'firmware_version': f"1.{random.randint(0, 9)}.{random.randint(0, 9)}",
                    'signal_strength': random.randint(-90, -30)
                }
            }
            sensor_data.append(reading)
        
        return sensor_data
    
    def generate_financial_transactions(self, count: int) -> List[Dict[str, Any]]:
        """Generate financial transaction data for numeric calculations"""
        transaction_types = ['deposit', 'withdrawal', 'transfer', 'payment', 'refund']
        currencies = ['USD', 'EUR', 'GBP', 'JPY', 'CAD']
        
        transactions = []
        for i in range(count):
            amount = Decimal(str(round(random.uniform(1.0, 10000.0), 2)))
            fee_rate = Decimal(str(round(random.uniform(0.001, 0.05), 4)))
            exchange_rate = Decimal(str(round(random.uniform(0.5, 2.0), 6)))
            
            transaction = {
                'id': i + 1,
                'transaction_type': random.choice(transaction_types),
                'amount': float(amount),
                'currency': random.choice(currencies),
                'fee_rate': float(fee_rate),
                'exchange_rate': float(exchange_rate),
                'account_id': random.randint(1000, 9999),
                'reference': f"TXN{uuid.uuid4().hex[:8].upper()}",
                'timestamp': datetime.now() - timedelta(
                    seconds=random.randint(0, 86400 * 30)  # Last 30 days
                ),
                'metadata': {
                    'ip_address': f"{random.randint(1,255)}.{random.randint(1,255)}.{random.randint(1,255)}.{random.randint(1,255)}",
                    'user_agent': 'PostgreSQL18-Playground-Test'
                }
            }
            transactions.append(transaction)
        
        return transactions
    
    def generate_sql_inserts(self, table_name: str, data: List[Dict[str, Any]]) -> List[str]:
        """Generate SQL INSERT statements from data"""
        if not data:
            return []
        
        # Get column names from first record
        columns = list(data[0].keys())
        
        sql_statements = []
        
        # Create table creation suggestion
        sql_statements.append(f"-- Generated data for {table_name}")
        sql_statements.append(f"-- Total records: {len(data)}")
        sql_statements.append("")
        
        # Generate batch inserts (1000 rows per batch)
        batch_size = 1000
        for batch_start in range(0, len(data), batch_size):
            batch_end = min(batch_start + batch_size, len(data))
            batch_data = data[batch_start:batch_end]
            
            # Start INSERT statement
            column_list = ', '.join(columns)
            sql_statements.append(f"INSERT INTO {table_name} ({column_list}) VALUES")
            
            # Add value rows
            value_rows = []
            for record in batch_data:
                values = []
                for col in columns:
                    value = record[col]
                    if value is None:
                        values.append('NULL')
                    elif isinstance(value, str):
                        # Escape single quotes
                        escaped_value = value.replace("'", "''")
                        values.append(f"'{escaped_value}'")
                    elif isinstance(value, (dict, list)):
                        # JSON data
                        json_str = json.dumps(value).replace("'", "''")
                        values.append(f"'{json_str}'")
                    elif isinstance(value, datetime):
                        values.append(f"'{value.isoformat()}'")
                    else:
                        values.append(str(value))
                
                value_rows.append(f"  ({', '.join(values)})")
            
            sql_statements.append(',\n'.join(value_rows) + ';')
            sql_statements.append("")
        
        return sql_statements


def main():
    parser = argparse.ArgumentParser(description='PostgreSQL 18 playground data generator')
    parser.add_argument('--type', required=True, 
                       choices=['products', 'bookings', 'profiles', 'sensors', 'transactions'],
                       help='Type of data to generate')
    parser.add_argument('--count', type=int, default=10000,
                       help='Number of records to generate')
    parser.add_argument('--format', choices=['json', 'sql'], default='json',
                       help='Output format')
    parser.add_argument('--output', help='Output file (default: stdout)')
    parser.add_argument('--seed', type=int, help='Random seed for reproducible data')
    parser.add_argument('--table-name', help='Table name for SQL output')
    
    args = parser.parse_args()
    
    generator = PG18DataGenerator(seed=args.seed)
    
    # Generate data based on type
    if args.type == 'products':
        data = generator.generate_products(args.count)
        table_name = args.table_name or 'products'
    elif args.type == 'bookings':
        data = generator.generate_bookings(args.count)
        table_name = args.table_name or 'room_bookings'
    elif args.type == 'profiles':
        data = generator.generate_user_profiles(args.count)
        table_name = args.table_name or 'user_profiles'
    elif args.type == 'sensors':
        data = generator.generate_sensor_data(args.count)
        table_name = args.table_name or 'sensor_readings'
    elif args.type == 'transactions':
        data = generator.generate_financial_transactions(args.count)
        table_name = args.table_name or 'financial_transactions'
    
    # Format output
    if args.format == 'json':
        output = json.dumps(data, indent=2, default=str)
    else:  # SQL
        sql_statements = generator.generate_sql_inserts(table_name, data)
        output = '\n'.join(sql_statements)
    
    # Write output
    if args.output:
        with open(args.output, 'w') as f:
            f.write(output)
        print(f"Generated {len(data)} {args.type} records to {args.output}", file=sys.stderr)
    else:
        print(output)


if __name__ == '__main__':
    main()