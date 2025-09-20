#
前几例讲解了原理和过程，大家可能无法对应到自动生成代码，还会用spring的注解去理解本项目；今天用对应源代码和自动生成的代码，让大家有个全貌的了解；

## http服务响应的编写和自动生成的代码示例
1. 需要编写的源码
此处定义了say_hello响应函数，
![源码](image.png)
![request](image-1.png)
1. 自动生成的代码
![serlet自动生成的代码](image-2.png)


## url中参数的解析
1. 源码
   ![alt text](image-3.png)
2. 自动生成的代码
![alt text](image-4.png)

## filter的路径匹配
1. 源码
![alt text](image-5.png)
2. 自动生成的代码
![alt text](image-6.png)

## http服务对filter的自动调用；
1. 定义是编写的代码
![alt text](image-7.png)
2. 自动生成的filter的调用代码
   ![alt text](image-8.png)

## 自动注入变量的生成
1. 源码

2. 自动生成的