// Lightweight Chart Library for Codex Switch
// Replaces Chart.js dependency with a minimal implementation

class SimpleChart {
    constructor(canvas, config) {
        this.canvas = canvas;
        this.ctx = canvas.getContext('2d');
        this.config = config;
        this.data = config.data;
        this.type = config.type;
        this.options = config.options || {};
        
        // Set canvas size
        this.resize();
        
        // Draw chart
        this.draw();
        
        // Handle window resize
        window.addEventListener('resize', () => this.resize());
    }
    
    resize() {
        const rect = this.canvas.getBoundingClientRect();
        this.canvas.width = rect.width * window.devicePixelRatio;
        this.canvas.height = rect.height * window.devicePixelRatio;
        this.ctx.scale(window.devicePixelRatio, window.devicePixelRatio);
        this.width = rect.width;
        this.height = rect.height;
    }
    
    draw() {
        this.ctx.clearRect(0, 0, this.width, this.height);
        
        if (this.type === 'bar') {
            this.drawBarChart();
        } else if (this.type === 'doughnut') {
            this.drawDoughnutChart();
        }
    }
    
    drawBarChart() {
        const dataset = this.data.datasets[0];
        const labels = this.data.labels;
        const values = dataset.data;
        const colors = dataset.backgroundColor;
        const borderColors = dataset.borderColor;
        
        if (!values || values.length === 0) return;
        
        const padding = 40;
        const chartWidth = this.width - padding * 2;
        const chartHeight = this.height - padding * 2;
        const barWidth = chartWidth / values.length * 0.6;
        const spacing = chartWidth / values.length * 0.4;
        const maxValue = Math.max(...values) || 1;
        
        // Draw axes
        this.ctx.strokeStyle = '#e0dbd6';
        this.ctx.lineWidth = 1;
        this.ctx.beginPath();
        this.ctx.moveTo(padding, padding);
        this.ctx.lineTo(padding, this.height - padding);
        this.ctx.lineTo(this.width - padding, this.height - padding);
        this.ctx.stroke();
        
        // Draw grid lines
        this.ctx.strokeStyle = 'rgba(107, 100, 96, 0.2)';
        for (let i = 0; i <= 5; i++) {
            const y = padding + (chartHeight / 5) * i;
            this.ctx.beginPath();
            this.ctx.moveTo(padding, y);
            this.ctx.lineTo(this.width - padding, y);
            this.ctx.stroke();
        }
        
        // Draw bars
        values.forEach((value, index) => {
            const x = padding + (index * (chartWidth / values.length)) + spacing / 2;
            const barHeight = (value / maxValue) * chartHeight;
            const y = this.height - padding - barHeight;
            
            // Draw bar
            this.ctx.fillStyle = colors[index % colors.length];
            this.ctx.fillRect(x, y, barWidth, barHeight);
            
            // Draw border
            this.ctx.strokeStyle = borderColors[index % borderColors.length];
            this.ctx.lineWidth = 2;
            this.ctx.strokeRect(x, y, barWidth, barHeight);
            
            // Draw label
            this.ctx.fillStyle = '#6b6460';
            this.ctx.font = '8px "Press Start 2P", monospace';
            this.ctx.textAlign = 'center';
            const label = labels[index];
            if (label) {
                const labelText = label.length > 8 ? label.substring(0, 6) + '..' : label;
                this.ctx.fillText(labelText, x + barWidth / 2, this.height - padding + 15);
            }
            
            // Draw value on top
            this.ctx.fillText(value.toString(), x + barWidth / 2, y - 5);
        });
        
        // Draw Y-axis labels
        this.ctx.fillStyle = '#6b6460';
        this.ctx.textAlign = 'right';
        for (let i = 0; i <= 5; i++) {
            const value = Math.round((maxValue / 5) * (5 - i));
            const y = padding + (chartHeight / 5) * i;
            this.ctx.fillText(value.toString(), padding - 5, y + 3);
        }
    }
    
    drawDoughnutChart() {
        const dataset = this.data.datasets[0];
        const labels = this.data.labels;
        const values = dataset.data;
        const colors = dataset.backgroundColor;
        const borderColors = dataset.borderColor;
        
        if (!values || values.length === 0) return;
        
        const centerX = this.width / 2;
        const centerY = this.height / 2;
        const radius = Math.min(this.width, this.height) / 2 - 40;
        const innerRadius = radius * 0.6;
        
        const total = values.reduce((sum, val) => sum + val, 0);
        let currentAngle = -Math.PI / 2;
        
        // Draw segments
        values.forEach((value, index) => {
            const angle = (value / total) * Math.PI * 2;
            
            // Draw segment
            this.ctx.beginPath();
            this.ctx.arc(centerX, centerY, radius, currentAngle, currentAngle + angle);
            this.ctx.arc(centerX, centerY, innerRadius, currentAngle + angle, currentAngle, true);
            this.ctx.closePath();
            
            this.ctx.fillStyle = colors[index % colors.length];
            this.ctx.fill();
            
            this.ctx.strokeStyle = borderColors[index % borderColors.length];
            this.ctx.lineWidth = 2;
            this.ctx.stroke();
            
            currentAngle += angle;
        });
        
        // Draw center circle to create doughnut effect
        this.ctx.beginPath();
        this.ctx.arc(centerX, centerY, innerRadius - 2, 0, Math.PI * 2);
        this.ctx.fillStyle = getComputedStyle(document.documentElement).getPropertyValue('--pixel-bg-secondary');
        this.ctx.fill();
        
        // Draw legend
        const legendX = 20;
        let legendY = 20;
        const legendSize = 10;
        const legendSpacing = 20;
        
        this.ctx.font = '8px "Press Start 2P", monospace';
        labels.forEach((label, index) => {
            // Draw color box
            this.ctx.fillStyle = colors[index % colors.length];
            this.ctx.fillRect(legendX, legendY, legendSize, legendSize);
            
            this.ctx.strokeStyle = borderColors[index % borderColors.length];
            this.ctx.lineWidth = 1;
            this.ctx.strokeRect(legendX, legendY, legendSize, legendSize);
            
            // Draw label
            this.ctx.fillStyle = '#6b6460';
            this.ctx.textAlign = 'left';
            const percentage = Math.round((values[index] / total) * 100);
            this.ctx.fillText(`${label} (${percentage}%)`, legendX + legendSize + 5, legendY + 8);
            
            legendY += legendSpacing;
        });
    }
    
    update() {
        this.draw();
    }
    
    destroy() {
        // Clean up if needed
        this.ctx.clearRect(0, 0, this.width, this.height);
    }
}

// Export for use in app.js
window.SimpleChart = SimpleChart;
