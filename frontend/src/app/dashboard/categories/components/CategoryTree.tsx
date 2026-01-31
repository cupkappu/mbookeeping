'use client';

import { Tree, Button, Modal, Form, Input, Select, ColorPicker, Space, message, Typography, Spin } from 'antd';
import { PlusOutlined, FolderOutlined } from '@ant-design/icons';
import { useState, useEffect } from 'react';
import { categoryApi } from '@/lib/api';
import type { Category } from '@/types';

const { Title, Text } = Typography;

interface CategoryTreeNode {
  title: string;
  key: string;
  icon?: React.ReactNode;
  children?: CategoryTreeNode[];
  isLeaf?: boolean;
  category: Category;
}

interface CategoryTreeProps {
  onRefresh?: () => void;
}

export function CategoryTree({ onRefresh }: CategoryTreeProps) {
  const [treeData, setTreeData] = useState<CategoryTreeNode[]>([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingCategory, setEditingCategory] = useState<Category | null>(null);
  const [parentId, setParentId] = useState<string | undefined>(undefined);
  const [form] = Form.useForm();

  const loadCategories = async () => {
    try {
      setLoading(true);
      const categories = await categoryApi.listTree();
      setTreeData(convertToTreeData(categories));
    } catch {
      message.error('Failed to load categories');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadCategories();
  }, []);

  const convertToTreeData = (categories: Category[], hasParent = false): CategoryTreeNode[] => {
    return categories.map((cat) => ({
      title: cat.name,
      key: cat.id,
      icon: <FolderOutlined style={{ color: cat.icon || '#1890ff' }} />,
      isLeaf: !hasParent && !cat.children,
      category: cat,
      children: cat.children ? convertToTreeData(cat.children, true) : undefined,
    }));
  };

  const handleAdd = (parentKey?: string) => {
    setEditingCategory(null);
    setParentId(parentKey);
    form.resetFields();
    setModalOpen(true);
  };

  const handleEdit = (category: Category) => {
    setEditingCategory(category);
    setParentId(undefined);
    form.setFieldsValue({
      name: category.name,
      type: category.type,
      color: category.icon,
    });
    setModalOpen(true);
  };

  const handleDelete = async (id: string) => {
    try {
      await categoryApi.delete(id);
      message.success('Category deleted');
      onRefresh?.();
      loadCategories();
    } catch {
      message.error('Failed to delete category');
    }
  };

  const handleModalOk = async () => {
    try {
      const values = await form.validateFields();
      const color = typeof values.color === 'string' ? values.color : '#1890ff';

      if (editingCategory) {
        await categoryApi.update(editingCategory.id, {
          name: values.name,
          type: values.type,
          icon: color,
        });
        message.success('Category updated');
      } else {
        await categoryApi.create({
          name: values.name,
          type: values.type,
          parent_id: parentId,
          icon: color,
        });
        message.success('Category created');
      }

      setModalOpen(false);
      onRefresh?.();
      loadCategories();
    } catch {
      // Validation failed or API error
    }
  };

  const treeProps = {
    showIcon: true,
    blockNode: true,
  };

  return (
    <div>
      <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Title level={4} style={{ margin: 0 }}>Category Management</Title>
        <Space>
          <Button type="primary" icon={<PlusOutlined />} onClick={() => handleAdd(undefined)}>
            Add Category
          </Button>
        </Space>
      </div>

      {loading ? (
        <div style={{ textAlign: 'center', padding: 40 }}>
          <Spin />
        </div>
      ) : (
        <Tree
          {...treeProps}
          treeData={treeData}
          titleRender={(node) => (
            <span>
              <span style={{ marginRight: 8 }}>{node.title}</span>
              <Text type="secondary" style={{ fontSize: 12 }}>
                ({node.category.type})
              </Text>
            </span>
          )}
        />
      )}

      <Modal
        title={editingCategory ? 'Edit Category' : 'Add Category'}
        open={modalOpen}
        onOk={handleModalOk}
        onCancel={() => setModalOpen(false)}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="Name"
            rules={[{ required: true, message: 'Please enter category name' }]}
          >
            <Input placeholder="Category name" />
          </Form.Item>

          <Form.Item
            name="type"
            label="Type"
            rules={[{ required: true, message: 'Please select type' }]}
          >
            <Select placeholder="Select type">
              <Select.Option value="EXPENSE">Expense</Select.Option>
              <Select.Option value="INCOME">Income</Select.Option>
              <Select.Option value="TRANSFER">Transfer</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item
            name="color"
            label="Color"
            initialValue="#1890ff"
          >
            <ColorPicker format="hex" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
