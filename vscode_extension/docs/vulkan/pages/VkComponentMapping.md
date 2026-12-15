[**VkComponentMapping**](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html) — Structure specifying a color component mapping

The `VkComponentMapping` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkComponentMapping {
    VkComponentSwizzle r;
    VkComponentSwizzle g;
    VkComponentSwizzle b;
    VkComponentSwizzle a;
} VkComponentMapping;
```

## Members

- `r` is a [VkComponentSwizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifying the component value placed in the R component of the output vector.
- `g` is a [VkComponentSwizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifying the component value placed in the G component of the output vector.
- `b` is a [VkComponentSwizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifying the component value placed in the B component of the output vector.
- `a` is a [VkComponentSwizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifying the component value placed in the A component of the output vector.
