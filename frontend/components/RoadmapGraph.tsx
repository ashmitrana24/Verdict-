"use client";

import React, { useMemo } from 'react';
import ReactFlow, { 
  Background, 
  Controls, 
  Edge, 
  Node, 
  Position,
  Handle,
  ConnectionLineType,
} from 'reactflow';
import 'reactflow/dist/style.css';
import { TopicProgress } from '@/lib/types';
import { useRouter } from 'next/navigation';

// Custom Node Component
const TopicNode = ({ data }: { data: TopicProgress }) => {
  const router = useRouter();
  const { topic, percentage, solvedCount, totalProblems } = data;
  const isLocked = percentage === 0;

  return (
    <div 
      onClick={() => router.push(`/topics/${topic.slug}`)}
      className={`group relative flex w-44 flex-col items-center justify-center rounded-3xl border-2 p-5 shadow-2xl transition-all hover:scale-105 cursor-pointer ${
        isLocked 
          ? 'border-border bg-surface/50 grayscale-[0.5]' 
          : 'border-primary/30 bg-surface shadow-primary/5'
      } hover:border-primary`}
    >
      <Handle type="target" position={Position.Top} className="!h-2 !w-2 !bg-primary !border-none" />
      
      <div className={`flex h-10 w-10 items-center justify-center rounded-2xl text-xl mb-3 transition-all ${
        isLocked ? 'bg-background/50' : 'bg-background shadow-lg group-hover:scale-110'
      }`}>
        {topic.icon}
      </div>
      
      <h3 className="text-center text-xs font-black uppercase tracking-tight text-white group-hover:text-primary transition-colors">
        {topic.name}
      </h3>

      {/* Progress Bar */}
      <div className="mt-4 w-full">
        <div className="flex items-center justify-between text-[8px] font-black uppercase tracking-tighter text-foreground/40 mb-1.5">
          <span>{solvedCount}/{totalProblems}</span>
          <span className={isLocked ? '' : 'text-primary'}>{percentage}%</span>
        </div>
        <div className="h-1 w-full overflow-hidden rounded-full bg-background/50">
          <div 
            className={`h-full transition-all duration-1000 ${isLocked ? 'bg-foreground/20' : 'bg-primary shadow-[0_0_8px_rgba(124,58,237,0.5)]'}`}
            style={{ width: `${percentage}%` }}
          />
        </div>
      </div>

      <Handle type="source" position={Position.Bottom} className="!h-2 !w-2 !bg-primary !border-none" />
    </div>
  );
};

const nodeTypes = {
  topicNode: TopicNode,
};

interface RoadmapGraphProps {
  topics: TopicProgress[];
}

export default function RoadmapGraph({ topics }: RoadmapGraphProps) {
  const { nodes, edges } = useMemo(() => {
    const nodes: Node[] = topics.map((tp) => ({
      id: tp.topic.id.toString(),
      type: 'topicNode',
      data: tp,
      position: { x: tp.topic.positionX, y: tp.topic.positionY },
    }));

    const edges: Edge[] = topics
      .filter((tp) => tp.topic.parentId)
      .map((tp) => {
        const isSourceSolved = topics.find(t => t.topic.id === tp.topic.parentId)?.percentage === 100;
        return {
          id: `e${tp.topic.parentId}-${tp.topic.id}`,
          source: tp.topic.parentId!.toString(),
          target: tp.topic.id.toString(),
          type: 'smoothstep',
          animated: true,
          style: { 
            stroke: tp.percentage > 0 ? '#7c3aed' : '#334155', 
            strokeWidth: 3,
            opacity: tp.percentage > 0 ? 1 : 0.4
          },
        };
      });

    return { nodes, edges };
  }, [topics]);

  return (
    <div className="h-[800px] w-full rounded-[40px] border border-border bg-surface/30 backdrop-blur-3xl overflow-hidden relative shadow-2xl">
      <div className="absolute top-8 left-8 z-10">
        <div className="flex items-center gap-3">
          <div className="h-3 w-3 animate-pulse rounded-full bg-primary shadow-[0_0_12px_rgba(124,58,237,0.8)]" />
          <h2 className="text-xl font-black tracking-tight text-white uppercase">Your CP Journey</h2>
        </div>
        <p className="mt-1 text-sm font-medium text-foreground/40">Follow the arrows to master competitive programming</p>
      </div>
      
      <ReactFlow
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        fitView
        fitViewOptions={{ padding: 0.2 }}
        minZoom={0.1}
        maxZoom={1}
        proOptions={{ hideAttribution: true }}
      >
        <Background color="#7c3aed" gap={40} size={1} variant={"dots" as any} opacity={0.1} />
        <Controls 
          showInteractive={false} 
          className="!bottom-8 !right-8 !flex-col !gap-4 !bg-transparent !border-none !shadow-none [&_button]:!bg-white [&_button]:!border-2 [&_button]:!border-border/10 [&_button]:!rounded-full [&_button]:!shadow-xl [&_button]:!h-6 [&_button]:!w-6 [&_button]:!flex [&_button]:!items-center [&_button]:!justify-center [&_button]:hover:!bg-primary/10 [&_button]:!transition-all [&_svg]:!fill-black [&_path]:!fill-black [&_svg]:!scale-75" 
        />
      </ReactFlow>
    </div>
  );
}
