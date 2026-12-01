<template>
    <div class="login-page">
        <div class="login-card">
            <a-form
                :model="formState"
                :rules="rules"
                ref="loginForm"
                @finish="handleFinish"
                class="login-form"
            >
                <a-form-item label="账户" name="username">
                    <a-input v-model:value="formState.username">
                        <template #prefix>
                            <UserOutlined style="color: rgba(0,0,0,.25)"/>
                        </template>
                    </a-input>
                </a-form-item>
                <a-form-item label="密码" name="password">
                    <a-input-password v-model:value="formState.password">
                        <template #prefix>
                            <LockOutlined style="color: rgba(0,0,0,.25)"/>
                        </template>
                    </a-input-password>
                </a-form-item>
                <a-form-item>
                    <a-button type="primary" html-type="submit" class="login-form-button">
                        登入
                    </a-button>
                </a-form-item>
            </a-form>
        </div>
    </div>
</template>

<script setup lang="ts">
    import { reactive, ref } from 'vue'
    import { useRouter, useRoute } from 'vue-router'
    import { message } from 'ant-design-vue'
    import { Login } from '../api/user'
    import { UserOutlined, LockOutlined } from '@ant-design/icons-vue'

    const router = useRouter()
    const route = useRoute()

    const loginForm = ref()

    const formState = reactive<{ username: string | undefined, password: string | undefined }>({
        username: undefined,
        password: undefined,
    })

    const rules = {
        username: [{ required: true, message: '请输入用户名' }],
        password: [{ required: true, message: '请输入密码' }],
    }

    // 取 redirect 参数中第一个合法的站内相对路径；非法（如嵌套的 /login?redirect=... 或外部地址）则返回空串
    function getRedirectTarget(): string {
        const raw = route.query.redirect
        const redirect = Array.isArray(raw) ? (raw[0] as string) : (raw as string)
        if (redirect && redirect.startsWith('/') && !redirect.startsWith('//') && !redirect.startsWith('/login')) {
            return redirect
        }
        return ''
    }

    const handleFinish = (values: any) => {
        Login(values).then(res => {
            if (res.data.flag) {
                message.success(res.data.msg);
                localStorage.setItem('jwt', res.data.data.token);
                localStorage.setItem('uid', res.data.data.uid);
                // 登录成功后跳回 redirect 目标路由，非法则回首页
                router.push(getRedirectTarget() || '/')
            } else {
                message.error(res.data.msg);
            }
        });
    }
</script>
<style scoped>
    .login-page {
        min-height: 100vh;
        background: url('../../assets/background.png') no-repeat center center / cover;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .login-card {
        width: 420px;
        max-width: 90vw;
        box-sizing: border-box;
        padding: 48px 32px;
        background: rgba(255, 255, 255, 0.72);
        backdrop-filter: blur(10px);
        -webkit-backdrop-filter: blur(10px);
        border-radius: 16px;
        box-shadow: 0 8px 32px rgba(0, 0, 0, 0.08);
    }

    .login-form {
        width: 100%;
    }

    .login-form-button {
        width: 100%;
        height: 48px;
        font-size: 16px;
        border-radius: 8px;
    }
</style>
