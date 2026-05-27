import React, { useEffect, useRef, useState } from 'react';
import * as d3 from 'd3';
import type { Topology, NodeType } from '../types';
import { getNodeTypeColor, getStatusColor } from '../utils';

interface TopologyGraphProps {
  topology: Topology;
  onNodeClick?: (nodeId: string) => void;
  alertNodes?: Set<string>;
  selectedNodeId?: string;
}

interface D3Node extends d3.SimulationNodeDatum {
  id: string;
  name: string;
  type: NodeType;
  status: string;
  cluster?: string;
  isCollapsed?: boolean;
  childCount?: number;
}

interface D3Link extends d3.SimulationLinkDatum<D3Node> {
  source: D3Node;
  target: D3Node;
  status: string;
}

const TopologyGraph: React.FC<TopologyGraphProps> = ({
  topology,
  onNodeClick,
  alertNodes,
  selectedNodeId
}) => {
  const svgRef = useRef<SVGSVGElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const [zoomLevel, setZoomLevel] = useState(1);
  const simulationRef = useRef<d3.Simulation<D3Node, D3Link> | null>(null);
  const gRef = useRef<d3.Selection<SVGGElement, unknown, null, undefined> | null>(null);

  useEffect(() => {
    if (!svgRef.current || !containerRef.current) return;

    const width = containerRef.current.clientWidth;
    const height = 500;
    const nodeCount = topology.stream.nodes.length;

    const baseRadius = Math.max(20, Math.min(40, 600 / nodeCount));
    const linkDistance = Math.max(100, Math.min(250, 1500 / Math.sqrt(nodeCount)));
    const chargeStrength = Math.max(-800, Math.min(-200, -4000 / nodeCount));
    const collisionRadius = baseRadius + Math.max(15, 800 / nodeCount);

    d3.select(svgRef.current).selectAll('*').remove();

    const svg = d3.select(svgRef.current)
      .attr('width', width)
      .attr('height', height);

    const zoom = d3.zoom<SVGSVGElement, unknown>()
      .scaleExtent([0.3, 3])
      .on('zoom', (event) => {
        if (gRef.current) {
          gRef.current.attr('transform', event.transform);
          setZoomLevel(event.transform.k);
        }
      });

    svg.call(zoom);

    const g = svg.append('g');
    gRef.current = g;

    const nodes: D3Node[] = topology.stream.nodes.map(n => ({
      id: n.id,
      name: n.name,
      type: n.type,
      status: alertNodes?.has(n.id) ? 'error' : n.status
    }));

    const nodeMap = new Map(nodes.map(n => [n.id, n]));

    const links: D3Link[] = topology.links.map(l => ({
      source: nodeMap.get(l.source)!,
      target: nodeMap.get(l.target)!,
      status: l.status
    }));

    const simulation = d3.forceSimulation<D3Node>(nodes)
      .force('link', d3.forceLink<D3Node>(links)
        .id(d => d.id)
        .distance(linkDistance)
        .strength(0.6)
      )
      .force('charge', d3.forceManyBody().strength(chargeStrength))
      .force('center', d3.forceCenter(width / 2, height / 2))
      .force('collision', d3.forceCollide<D3Node>()
        .radius(collisionRadius)
        .strength(0.9)
      )
      .force('x', d3.forceX(width / 2).strength(0.1))
      .force('y', d3.forceY(height / 2).strength(0.1))
      .alphaDecay(0.02)
      .velocityDecay(0.4);

    simulationRef.current = simulation;

    const defs = svg.append('defs');

    const gradient = defs.append('radialGradient')
      .attr('id', 'nodeGradient')
      .attr('cx', '30%')
      .attr('cy', '30%');

    gradient.append('stop')
      .attr('offset', '0%')
      .attr('stop-color', '#fff')
      .attr('stop-opacity', 0.3);

    gradient.append('stop')
      .attr('offset', '100%')
      .attr('stop-color', '#000')
      .attr('stop-opacity', 0.1);

    defs.append('filter')
      .attr('id', 'drop-shadow')
      .append('feDropShadow')
      .attr('dx', 0)
      .attr('dy', 2)
      .attr('stdDeviation', 3)
      .attr('flood-opacity', 0.3);

    defs.append('marker')
      .attr('id', 'arrowhead')
      .attr('viewBox', '-0 -5 10 10')
      .attr('refX', baseRadius + 10)
      .attr('refY', 0)
      .attr('orient', 'auto')
      .attr('markerWidth', 6)
      .attr('markerHeight', 6)
      .append('path')
      .attr('d', 'M 0,-5 L 10,0 L 0,5')
      .attr('fill', '#999');

    const link = g.append('g')
      .attr('class', 'links')
      .selectAll('line')
      .data(links)
      .enter()
      .append('line')
      .attr('stroke', d => getStatusColor(d.status))
      .attr('stroke-width', d => d.status === 'error' ? 3 : 2)
      .attr('stroke-opacity', 0.6)
      .attr('marker-end', 'url(#arrowhead)');

    const node = g.append('g')
      .attr('class', 'nodes')
      .selectAll('g')
      .data(nodes)
      .enter()
      .append('g')
      .style('cursor', 'pointer')
      .attr('filter', 'url(#drop-shadow)')
      .on('click', (event, d) => {
        event.stopPropagation();
        onNodeClick?.(d.id);
      });

    node.append('circle')
      .attr('r', baseRadius)
      .attr('fill', d => getNodeTypeColor(d.type))
      .attr('stroke', d => {
        if (d.id === selectedNodeId) return '#ffd700';
        return d.status === 'error' ? '#ff4d4f' : '#fff';
      })
      .attr('stroke-width', d => {
        if (d.id === selectedNodeId) return 4;
        return d.status === 'error' ? 3 : 2;
      })
      .attr('fill', d => getNodeTypeColor(d.type));

    const showLabels = zoomLevel > 0.6 || nodeCount <= 15;

    node.append('text')
      .text(d => d.name)
      .attr('text-anchor', 'middle')
      .attr('dy', baseRadius + 16)
      .attr('fill', '#333')
      .attr('font-size', d => Math.max(10, Math.min(14, 80 / d.name.length)))
      .attr('font-weight', '500')
      .style('display', showLabels ? 'block' : 'none')
      .style('text-shadow', '0 1px 2px rgba(255,255,255,0.8)');

    node.append('text')
      .text(d => {
        const labels: Record<string, string> = {
          pusher: '推',
          edge: '边',
          origin: '源',
          player: '播'
        };
        return labels[d.type] || d.type.charAt(0).toUpperCase();
      })
      .attr('text-anchor', 'middle')
      .attr('dy', 5)
      .attr('fill', '#fff')
      .attr('font-size', Math.max(14, baseRadius * 0.5))
      .attr('font-weight', 'bold');

    if (alertNodes && alertNodes.size > 0) {
      node.filter(d => d.status === 'error')
        .append('circle')
        .attr('r', baseRadius + 8)
        .attr('fill', 'none')
        .attr('stroke', '#ff4d4f')
        .attr('stroke-width', 2)
        .attr('stroke-dasharray', '4 2')
        .style('animation', 'pulse 2s infinite');
    }

    node.call(d3.drag<SVGGElement, D3Node>()
      .on('start', (event, d) => {
        if (!event.active) simulation.alphaTarget(0.3).restart();
        d.fx = d.x;
        d.fy = d.y;
      })
      .on('drag', (event, d) => {
        d.fx = Math.max(baseRadius, Math.min(width - baseRadius, event.x));
        d.fy = Math.max(baseRadius, Math.min(height - baseRadius, event.y));
      })
      .on('end', (event, d) => {
        if (!event.active) simulation.alphaTarget(0);
        d.fx = null;
        d.fy = null;
      }) as any);

    simulation.on('tick', () => {
      link
        .attr('x1', d => (d.source as D3Node).x!)
        .attr('y1', d => (d.source as D3Node).y!)
        .attr('x2', d => (d.target as D3Node).x!)
        .attr('y2', d => (d.target as D3Node).y!);

      node.attr('transform', d => `translate(${d.x},${d.y})`);
    });

    simulation.force('link')?.initialize(nodes);

    setTimeout(() => {
      simulation.alpha(0.3).restart();
    }, 100);

    return () => {
      simulation.stop();
    };
  }, [topology, onNodeClick, alertNodes, selectedNodeId]);

  useEffect(() => {
    if (!gRef.current) return;
    const showLabels = zoomLevel > 0.6 || topology.stream.nodes.length <= 15;
    gRef.current.selectAll('.nodes text')
      .style('display', showLabels ? 'block' : 'none');
  }, [zoomLevel, topology.stream.nodes.length]);

  return (
    <div
      ref={containerRef}
      style={{
        width: '100%',
        height: 500,
        position: 'relative',
        border: '1px solid #f0f0f0',
        borderRadius: 8,
        overflow: 'hidden'
      }}
    >
      <svg ref={svgRef} />
      <div
        style={{
          position: 'absolute',
          bottom: 16,
          right: 16,
          background: 'rgba(255,255,255,0.9)',
          padding: '8px 12px',
          borderRadius: 4,
          fontSize: 12,
          color: '#666',
          boxShadow: '0 2px 8px rgba(0,0,0,0.1)'
        }}
      >
        缩放: {(zoomLevel * 100).toFixed(0)}% | 节点: {topology.stream.nodes.length}
      </div>
      <style>{`
        @keyframes pulse {
          0% { r: ${35}; opacity: 0.8; }
          50% { r: ${45}; opacity: 0.4; }
          100% { r: ${35}; opacity: 0.8; }
        }
      `}</style>
    </div>
  );
};

export default TopologyGraph;
