'use client';

import { Alert, Tree, Button, Modal, Form, Input, Select, ColorPicker, Popconfirm, Space, Tag, message, Typography, Spin } from 'antd';
import { DeleteOutlined, EditOutlined, FolderOutlined, PlusOutlined } from '@ant-design/icons';
import { useState, useEffect, useMemo } from 'react';
import { categoryApi, transactionApi } from '@/lib/api';
import type { Category, CategoryType } from '@/types';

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

function convertToTreeData(categories: Category[], hasParent = false): CategoryTreeNode[] {
  return categories.map((cat) => ({
    title: cat.name,
    key: cat.id,
    icon: <FolderOutlined style={{ color: cat.icon || '#1890ff' }} />,
    isLeaf: !hasParent && !cat.children,
    category: cat,
    children: cat.children ? convertToTreeData(cat.children, true) : undefined,
  }));
}

function flattenCategories(categories: Category[]): Category[] {
  return categories.flatMap((category) => [category, ...flattenCategories(category.children || [])]);
}

export function CategoryTree({ onRefresh }: CategoryTreeProps) {
  const [treeData, setTreeData] = useState<CategoryTreeNode[]>([]);
  const [flatCategories, setFlatCategories] = useState<Category[]>([]);
  const [usageCounts, setUsageCounts] = useState<Record<string, number>>({});
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingCategory, setEditingCategory] = useState<Category | null>(null);
  const [parentId, setParentId] = useState<string | undefined>(undefined);
  const [form] = Form.useForm();

  const refreshCategories = async () => {
    try {
      setLoading(true);
      const [categories, transactionResponse] = await Promise.all([
        categoryApi.listTree(),
        transactionApi.list({ page: 1, page_size: 500 }).catch(() => ({ transactions: [], total: 0 })),
      ]);
      const flat = flattenCategories(categories);
      const nextUsageCounts = transactionResponse.transactions.reduce<Record<string, number>>((acc, transaction) => {
        if (transaction.category_id) {
          acc[transaction.category_id] = (acc[transaction.category_id] || 0) + 1;
        }
        return acc;
      }, {});

      setTreeData(convertToTreeData(categories));
      setFlatCategories(flat);
      setUsageCounts(nextUsageCounts);
    } catch {
      message.error('Failed to load categories');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void refreshCategories();
  }, []);

  const handleAdd = (parentKey?: string) => {
    setEditingCategory(null);
    setParentId(parentKey);
    form.resetFields();
    const parentCategory = parentKey ? flatCategories.find((category) => category.id === parentKey) : undefined;
    form.setFieldsValue({
      type: parentCategory?.type,
    });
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
    if (usageCounts[id] > 0) {
      message.error('This category is already referenced by transactions and cannot be deleted safely.');
      return;
    }
    try {
      await categoryApi.delete(id);
      message.success('Category deleted');
      onRefresh?.();
      void refreshCategories();
    } catch {
      message.error('Failed to delete category');
    }
  };

  const handleModalOk = async () => {
    try {
      const values = await form.validateFields();
      const color = values.color?.toHexString?.() || (typeof values.color === 'string' ? values.color : '#1890ff');
      const selectedType = values.type as CategoryType;
      const parentCategory = parentId ? flatCategories.find((category) => category.id === parentId) : undefined;
      const currentUsageCount = editingCategory ? usageCounts[editingCategory.id] || 0 : 0;
      const hasChildren = editingCategory ? flatCategories.some((category) => category.parent_id === editingCategory.id) : false;

      if (parentCategory && parentCategory.type !== selectedType) {
        message.error('Child category type must match its parent category type.');
        return;
      }
      if (editingCategory && selectedType !== editingCategory.type && (currentUsageCount > 0 || hasChildren)) {
        message.error('This category type is locked because it already has child categories or linked transactions.');
        return;
      }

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
      void refreshCategories();
    } catch {
      // Validation failed or API error
    }
  };

  const treeProps = {
    showIcon: true,
    blockNode: true,
  };

  const parentCategory = useMemo(
    () => (parentId ? flatCategories.find((category) => category.id === parentId) : undefined),
    [flatCategories, parentId]
  );
  const editingUsageCount = editingCategory ? usageCounts[editingCategory.id] || 0 : 0;
  const editingHasChildren = editingCategory ? flatCategories.some((category) => category.parent_id === editingCategory.id) : false;
  const typeLocked = Boolean(
    parentCategory
      || (editingCategory && (editingHasChildren || editingUsageCount > 0))
  );
  const typeHelp = parentCategory
    ? `Child categories inherit the parent type: ${parentCategory.type}.`
    : editingCategory && editingHasChildren
      ? 'Type is locked because this category already has child categories.'
      : editingCategory && editingUsageCount > 0
        ? `Type is locked because ${editingUsageCount} transaction document(s) already reference this category.`
        : undefined;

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
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 12, width: '100%' }}>
              <span>
                <span style={{ marginRight: 8 }}>{node.title}</span>
                <Text type="secondary" style={{ fontSize: 12 }}>
                  ({node.category.type})
                </Text>
                {(usageCounts[node.category.id] || 0) > 0 ? (
                  <Tag style={{ marginInlineStart: 8 }} color="processing">
                    {usageCounts[node.category.id]} txn
                  </Tag>
                ) : null}
              </span>
              <Space size={0} onClick={(event) => event.stopPropagation()}>
                <Button type="text" size="small" icon={<PlusOutlined />} onClick={() => handleAdd(node.category.id)} />
                <Button type="text" size="small" icon={<EditOutlined />} onClick={() => handleEdit(node.category)} />
                <Popconfirm
                  title="Delete category?"
                  description="This action cannot be undone."
                  okText="Delete"
                  cancelText="Cancel"
                  onConfirm={() => handleDelete(node.category.id)}
                >
                  <Button type="text" size="small" danger icon={<DeleteOutlined />} />
                </Popconfirm>
              </Space>
            </div>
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
          {typeHelp ? (
            <Alert
              type="info"
              showIcon
              message={typeHelp}
              style={{ marginBottom: 16 }}
            />
          ) : null}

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
            help={typeHelp}
            rules={[{ required: true, message: 'Please select type' }]}
          >
            <Select placeholder="Select type" disabled={typeLocked}>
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
