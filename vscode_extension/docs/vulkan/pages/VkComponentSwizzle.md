[**VkComponentSwizzle**](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) — Specify how a component is swizzled

Possible values of the members of [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html), specifying the component values placed in each component of the output vector, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkComponentSwizzle {
    VK_COMPONENT_SWIZZLE_IDENTITY = 0,
    VK_COMPONENT_SWIZZLE_ZERO = 1,
    VK_COMPONENT_SWIZZLE_ONE = 2,
    VK_COMPONENT_SWIZZLE_R = 3,
    VK_COMPONENT_SWIZZLE_G = 4,
    VK_COMPONENT_SWIZZLE_B = 5,
    VK_COMPONENT_SWIZZLE_A = 6,
} VkComponentSwizzle;
```

## Description

- [VK\_COMPONENT\_SWIZZLE\_IDENTITY](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifies that the component is set to the identity swizzle.
- [VK\_COMPONENT\_SWIZZLE\_ZERO](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifies that the component is set to zero.
- [VK\_COMPONENT\_SWIZZLE\_ONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifies that the component is set to either 1 or 1.0, depending on whether the type of the image view format is integer or floating-point respectively, as determined by the [Format Definition](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-definition) section for each [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html).
- [VK\_COMPONENT\_SWIZZLE\_R](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifies that the component is set to the value of the R component of the image.
- [VK\_COMPONENT\_SWIZZLE\_G](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifies that the component is set to the value of the G component of the image.
- [VK\_COMPONENT\_SWIZZLE\_B](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifies that the component is set to the value of the B component of the image.
- [VK\_COMPONENT\_SWIZZLE\_A](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) specifies that the component is set to the value of the A component of the image.

Setting the identity swizzle on a component is equivalent to setting the identity mapping on that component. That is:

| Component | Identity Mapping |
|---|---|
| `components.r` | [VK\_COMPONENT\_SWIZZLE\_R](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) |
| `components.g` | [VK\_COMPONENT\_SWIZZLE\_G](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) |
| `components.b` | [VK\_COMPONENT\_SWIZZLE\_B](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) |
| `components.a` | [VK\_COMPONENT\_SWIZZLE\_A](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html) |

Table 1. Component Mappings Equivalent To [VK\_COMPONENT\_SWIZZLE\_IDENTITY](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html)
