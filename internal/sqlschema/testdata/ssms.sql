USE [Shop]
GO
/****** Object:  Table [dbo].[Customers]    Script Date: 1/1/2026 ******/
SET ANSI_NULLS ON
GO
SET QUOTED_IDENTIFIER ON
GO
CREATE TABLE [dbo].[Customers](
	[Id] [int] IDENTITY(1,1) NOT NULL,
	[Name] [nvarchar](100) NOT NULL,
	[Notes] [nvarchar](max) SPARSE NULL,
 CONSTRAINT [PK_Customers] PRIMARY KEY CLUSTERED 
(
	[Id] ASC
)WITH (PAD_INDEX = OFF, STATISTICS_NORECOMPUTE = OFF) ON [PRIMARY]
) ON [PRIMARY] TEXTIMAGE_ON [PRIMARY]
GO
CREATE TABLE [sales].[Invoices](
	[Id] [uniqueidentifier] ROWGUIDCOL NOT NULL,
	[CustomerId] [int] NULL,
	[Total] AS ([Net]+[Tax]),
	[Net] [decimal](18, 2) NOT NULL,
	[Tax] [decimal](18, 2) NOT NULL
) ON [PRIMARY]
GO
ALTER TABLE [sales].[Invoices] ADD  CONSTRAINT [DF_Id]  DEFAULT (newid()) FOR [Id]
GO
ALTER TABLE [sales].[Invoices]  WITH CHECK ADD  CONSTRAINT [FK_Invoices_Customers] FOREIGN KEY([CustomerId])
REFERENCES [dbo].[Customers] ([Id])
GO
ALTER TABLE [sales].[Invoices] CHECK CONSTRAINT [FK_Invoices_Customers]
GO
CREATE UNIQUE NONCLUSTERED INDEX [IX_Customers_Name] ON [dbo].[Customers]
(
	[Name] ASC
) ON [PRIMARY]
GO
CREATE PROCEDURE [dbo].[Report] AS
BEGIN
	CREATE TABLE #totals (id int);
	SELECT 1;
END
GO
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'Audit')
BEGIN
    CREATE TABLE Audit (Id int PRIMARY KEY, Note nvarchar(10) DEFAULT N'x')
END
GO
